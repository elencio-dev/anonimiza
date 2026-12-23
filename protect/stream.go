package protect

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strings"

	"github.com/elencio-dev/anonimiza"
)

// Fragment is a piece of text inside an event of a streaming response. The text is
// the string in Object[Field].
type Fragment struct {
	// ID tells apart the texts that a response interleaves, such as alternative
	// answers and tool calls. Pieces with the same ID form one text.
	ID     string
	Object map[string]any
	Field  string
	// JSON is true if the text is a JSON document, such as the arguments of a tool.
	JSON bool
}

// Adapter knows where a provider puts text in the events of its streaming responses.
// It returns the fragments of an event, even if their text is empty, and the texts that
// end with it, each one given by its ID or, to include several, by a prefix followed
// by "*". The result must only depend on the event. An event that it does
// not recognize has neither, and its strings are restored one by one.
//
// Package providers has adapters for the best known services.
type Adapter func(event map[string]any) (fragments []Fragment, ended []string)

// maxEvent limits an event when Transport.MaxBytes does not.
const maxEvent = 64 << 20

// restoredStream restores the events of a response as they arrive.
type restoredStream struct {
	body     io.ReadCloser
	in       *bufio.Reader
	out      bytes.Buffer
	err      error // returned after out is read
	limit    int64
	byLine   bool // each line is an event, as in application/x-ndjson
	session  *anonimiza.Session
	adapters []Adapter
	texts    map[string]*openText
	order    []string // of texts, to flush them always in the same order
}

// openText is a text whose end has not arrived.
type openText struct {
	stream *anonimiza.Stream
	// template is the last event with a piece of this text, in which only that piece
	// is not empty. It carries what is left when the text ends.
	template []byte
	prefix   []byte // of the line, such as "data: "
	suffix   []byte // end of the line and, in SSE, of the event
	name     []byte // the "event:" line, if any
	adapter  Adapter
}

func newRestoredStream(body io.ReadCloser, s *anonimiza.Session, adapters []Adapter, limit int64, byLine bool) io.ReadCloser {
	if limit <= 0 {
		limit = maxEvent
	}
	return &restoredStream{body: body, in: bufio.NewReader(body), session: s, adapters: adapters,
		limit: limit, byLine: byLine, texts: map[string]*openText{}}
}

func (r *restoredStream) Close() error { return r.body.Close() }

func (r *restoredStream) Read(p []byte) (int, error) {
	for r.out.Len() == 0 {
		if r.err != nil {
			return 0, r.err
		}
		r.next()
	}
	return r.out.Read(p)
}

// next reads one event: a line or, in SSE, lines up to an empty one.
func (r *restoredStream) next() {
	var lines [][]byte
	var size int64
	for {
		line, err := r.readLine(r.limit - size)
		size += int64(len(line))
		if len(line) > 0 {
			lines = append(lines, line)
		}
		if err != nil {
			// Even if the response was interrupted, everything that came is delivered.
			r.event(lines)
			r.flush("*")
			r.err = err
			return
		}
		content := bytes.TrimRight(line, "\r\n")
		if len(content) == 0 || r.byLine {
			r.event(lines)
			return
		}
	}
}

func (r *restoredStream) readLine(limit int64) ([]byte, error) {
	var line []byte
	for {
		part, err := r.in.ReadSlice('\n')
		if int64(len(line)+len(part)) > limit {
			return nil, ErrTooLarge
		}
		line = append(line, part...)
		if err != bufio.ErrBufferFull {
			return line, err
		}
	}
}

// event writes the restored event to out.
func (r *restoredStream) event(lines [][]byte) {
	var name []byte
	at := -1 // the line with the data
	var prefix []byte
	for i, line := range lines {
		switch {
		case bytes.HasPrefix(line, []byte("event:")):
			name = line
		case bytes.HasPrefix(line, []byte("data:")), r.byLine:
			if at >= 0 { // data in several lines: no known provider does it
				at = -2
			} else if at == -1 {
				at = i
			}
		}
	}
	if at < 0 {
		r.copy(lines)
		return
	}
	line := lines[at]
	if !r.byLine {
		prefix = line[:len("data:")]
		if bytes.HasPrefix(line[len(prefix):], []byte(" ")) {
			prefix = line[:len(prefix)+1]
		}
	}
	doc := bytes.TrimRight(line[len(prefix):], "\r\n")
	if string(doc) == "[DONE]" {
		r.flush("*")
	}
	if !json.Valid(doc) {
		r.copy(lines)
		return
	}
	suffix := line[len(prefix)+len(doc):]
	restored := r.document(doc, prefix, suffix, name)
	lines[at] = append(append(append([]byte(nil), prefix...), restored...), suffix...)
	r.copy(lines)
}

func (r *restoredStream) copy(lines [][]byte) {
	for _, line := range lines {
		r.out.Write(line)
	}
}

func (r *restoredStream) document(doc, prefix, suffix, name []byte) []byte {
	event, ok := decodeObject(doc)
	if !ok {
		return transformJSON(doc, visitor{text: r.session.RestoreResponse})
	}
	for _, adapter := range r.adapters {
		fragments, ended := adapter(event)
		if len(fragments) == 0 && len(ended) == 0 {
			continue
		}
		if len(fragments) == 0 {
			for _, id := range ended {
				r.flush(id)
			}
			break // it may repeat the whole text
		}
		texts, changed := r.fragments(adapter, fragments, ended)
		for _, id := range ended {
			r.flush(id)
		}

		// What is not a fragment is complete, such as the tool calls of some services.
		for _, f := range fragments {
			f.Object[f.Field] = ""
		}
		empty := encode(event)
		for _, f := range fragments {
			if t := r.texts[f.ID]; t != nil {
				t.template, t.prefix, t.suffix, t.name = empty, prefix, suffix, name
			}
		}
		rest := transformJSON(empty, visitor{text: r.session.RestoreResponse})
		if !changed && bytes.Equal(rest, empty) {
			return doc
		}
		event, _ = decodeObject(rest)
		fragments, _ = adapter(event)
		for i, f := range fragments {
			f.Object[f.Field] = texts[i]
		}
		return encode(event)
	}
	return transformJSON(doc, visitor{text: r.session.RestoreResponse})
}

// fragments passes the fragments of an event to their texts and returns what to show.
func (r *restoredStream) fragments(adapter Adapter, fragments []Fragment, ended []string) (texts []string, changed bool) {
	for i, f := range fragments {
		t := r.texts[f.ID]
		if t == nil {
			t = &openText{stream: r.session.Stream(), adapter: adapter}
			if f.JSON {
				t.stream = r.session.StreamJSON()
			}
			r.texts[f.ID] = t
			r.order = append(r.order, f.ID)
		}
		piece, _ := f.Object[f.Field].(string)
		out := t.stream.Write(piece)
		last := true // piece of this text in the event
		for _, other := range fragments[i+1:] {
			last = last && other.ID != f.ID
		}
		if last && endsWith(ended, f.ID) {
			out += t.stream.Flush()
			r.close(f.ID)
		}
		texts = append(texts, out)
		changed = changed || out != piece
	}
	return texts, changed
}

func endsWith(ended []string, id string) bool {
	for _, e := range ended {
		if e == id || strings.HasSuffix(e, "*") && strings.HasPrefix(id, e[:len(e)-1]) {
			return true
		}
	}
	return false
}

func (r *restoredStream) close(id string) {
	delete(r.texts, id)
	for i := range r.order {
		if r.order[i] == id {
			r.order = append(r.order[:i:i], r.order[i+1:]...)
			return
		}
	}
}

// flush ends texts, writing in new events what was held back from them.
func (r *restoredStream) flush(ended string) {
	for _, id := range append([]string(nil), r.order...) {
		if !endsWith([]string{ended}, id) {
			continue
		}
		t := r.texts[id]
		r.close(id)
		rest := t.stream.Flush()
		if rest == "" {
			continue
		}
		event, _ := decodeObject(t.template)
		fragments, _ := t.adapter(event)
		keepFragments(event, fragments)
		for _, f := range fragments {
			if f.ID == id {
				f.Object[f.Field] = rest
				break
			}
		}
		if r.out.Len() > 0 && !r.byLine { // the response may end without them
			for !bytes.HasSuffix(r.out.Bytes(), []byte("\n\n")) && !bytes.HasSuffix(r.out.Bytes(), []byte("\r\n\r\n")) {
				r.out.WriteByte('\n')
			}
		}
		r.out.Write(t.name)
		r.out.Write(t.prefix)
		r.out.Write(encode(event))
		r.out.Write(t.suffix)
		if !r.byLine {
			r.out.WriteByte('\n') // an empty line ends the event
		}
	}
}

// keepFragments empties the lists of an event that have no fragments, and removes the
// other elements from the ones that have. Otherwise, repeating the event could repeat
// something else in it, such as a tool call.
func keepFragments(v any, fragments []Fragment) (has bool) {
	switch v := v.(type) {
	case map[string]any:
		for _, f := range fragments {
			has = has || reflect.ValueOf(f.Object).Pointer() == reflect.ValueOf(v).Pointer()
		}
		for key, value := range v {
			if list, ok := value.([]any); ok {
				kept := []any{}
				for _, item := range list {
					if keepFragments(item, fragments) {
						kept = append(kept, item)
					}
				}
				v[key] = kept
				has = has || len(kept) > 0
			} else if keepFragments(value, fragments) {
				has = true
			}
		}
	}
	return has
}

func decodeObject(doc []byte) (map[string]any, bool) {
	d := json.NewDecoder(bytes.NewReader(doc))
	d.UseNumber() // numbers keep all their digits
	var event map[string]any
	return event, d.Decode(&event) == nil && event != nil
}

func encode(event map[string]any) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(event) // it came from JSON
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

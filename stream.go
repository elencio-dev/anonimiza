package anonimiza

import (
	"encoding/json"
	"regexp"
)

// Stream restores a text that arrives in pieces, in which a marker may be split. The
// result is the same as calling RestoreResponse on the whole text. Create it with
// Session.Stream. It must not be used concurrently.
type Stream struct {
	session *Session
	escape  bool
	pending string // the end of the text, which may be the start of a marker
	inWord  bool   // whether the character before pending belongs to a word
}

// Stream returns a Stream that restores this session's markers.
func (s *Session) Stream() *Stream { return &Stream{session: s} }

// StreamJSON is like Stream, for pieces of a JSON document, such as the arguments of
// a tool. Values are escaped to fit in the document's strings.
func (s *Session) StreamJSON() *Stream { return &Stream{session: s, escape: true} }

// rePartialMarker matches the end of a text that may be the start of a marker
// accepted by reAlteredMarker.
var rePartialMarker = regexp.MustCompile(
	`(?:\\|\\?\[ ?(?:[A-Za-z]{1,12}(?:\\|(?:\\?_|[ \-])(?:[0-9A-Fa-f]{1,16} ?\\?)?)?)?` +
		`|\b[A-Z]{1,12}(?:\\|\\?_(?:[0-9A-F]{1,16})?)?)$`)

// Write receives the next piece and returns what can already be shown, holding back
// what may be part of a marker.
func (st *Stream) Write(piece string) string {
	text := st.before() + st.pending + piece
	cut := len(text)
	if m := rePartialMarker.FindStringIndex(text); m != nil {
		cut = m[0]
	}
	return st.release(text, cut, false)
}

// Flush returns what was held back. Call it when the text ends.
func (st *Stream) Flush() string {
	text := st.before() + st.pending
	return st.release(text, len(text), true)
}

// before stands for the characters already returned: only whether they form a word
// matters, and "x" is not part of any marker.
func (st *Stream) before() string {
	if st.inWord {
		return "x"
	}
	return ""
}

func (st *Stream) release(text string, cut int, complete bool) string {
	start := len(st.before())
	st.pending = text[cut:]
	if cut > start {
		c := text[cut-1]
		st.inWord = isASCIIAlnum(c) || c == '_'
	}
	return st.session.restoreResponse(text[:cut], st.escape, complete)[start:]
}

// escapeJSON returns the value as it is written inside a JSON string.
func escapeJSON(value string) string {
	b, _ := json.Marshal(value) // a string can always be encoded
	return string(b[1 : len(b)-1])
}

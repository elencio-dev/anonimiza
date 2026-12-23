// Package eval compares what the library detects with data marked by hand.
package eval

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/elencio-dev/anonimiza"
)

// Other marks personal data of kinds that the library does not look for.
const Other anonimiza.Kind = "OUTRO"

var kinds = map[anonimiza.Kind]bool{Other: true}

func init() {
	for _, k := range anonimiza.Kinds() {
		kinds[k] = true
	}
}

// Span is a stretch of text with personal data.
type Span = anonimiza.Finding

// Find returns what the library detects.
func Find(text string, options ...anonimiza.Option) []Span {
	return anonimiza.NewSession(options...).Detect(text)
}

var (
	reMark     = regexp.MustCompile(`(?s)^\{\{\s*([^\s:{}]+)\s*:(.+?)\}\}`)
	noAccents  = strings.NewReplacer("Ç", "C", "Ã", "A", "Í", "I")
	errMarking = errors.New("expected {{KIND:value}}, with one of the known kinds")
)

// Unmark returns the original text and the data marked in it as {{KIND:value}}. Its
// errors do not repeat the text.
func Unmark(marked string) (string, []Span, error) {
	var text strings.Builder
	var data []Span
	for pos := 0; ; {
		i := strings.Index(marked[pos:], "{{")
		if i < 0 {
			text.WriteString(marked[pos:])
			return text.String(), data, nil
		}
		text.WriteString(marked[pos : pos+i])
		pos += i
		fail := fmt.Errorf("line %d: %w", LineOf(marked, pos), errMarking)
		m := reMark.FindStringSubmatch(marked[pos:])
		if m == nil || strings.Contains(m[2], "{{") {
			return "", nil, fail
		}
		kind := anonimiza.Kind(noAccents.Replace(strings.ToUpper(m[1])))
		value := strings.TrimSpace(m[2])
		if !kinds[kind] || value == "" {
			return "", nil, fail
		}
		start := text.Len() + strings.Index(m[2], value)
		text.WriteString(m[2])
		data = append(data, Span{Kind: kind, Start: start, End: start + len(value)})
		pos += len(m[0])
	}
}

// LineOf returns the line of a position, counted from 1.
func LineOf(text string, pos int) int { return 1 + strings.Count(text[:pos], "\n") }

// Counts of one kind of data.
type Counts struct{ Marked, Protected, Partial, Missed int }

// Mistake is data that was not fully replaced, or a finding that is not data.
type Mistake struct {
	What string // missed, partial or wrong
	Span
	Doc int // as given to Result.Add
}

// Result accumulates the comparison of several texts.
type Result struct {
	ByKind          map[anonimiza.Kind]*Counts
	Total           Counts
	Findings, Wrong int
	WrongByKind     map[anonimiza.Kind]int
	Mistakes        []Mistake
}

// Add compares the detection on a text with the data in it.
func (r *Result) Add(doc int, text string, data []Span, options ...anonimiza.Option) {
	if r.ByKind == nil {
		r.ByKind, r.WrongByKind = map[anonimiza.Kind]*Counts{}, map[anonimiza.Kind]int{}
	}
	found := Find(text, options...)
	for _, s := range data {
		if r.ByKind[s.Kind] == nil {
			r.ByKind[s.Kind] = &Counts{}
		}
		hidden := 0
		for _, f := range found {
			hidden += overlap(s, f)
		}
		for _, c := range []*Counts{r.ByKind[s.Kind], &r.Total} {
			c.Marked++
			switch hidden {
			case s.End - s.Start:
				c.Protected++
			case 0:
				c.Missed++
			default:
				c.Partial++
			}
		}
		if hidden == 0 {
			r.Mistakes = append(r.Mistakes, Mistake{"missed", s, doc})
		} else if hidden < s.End-s.Start {
			r.Mistakes = append(r.Mistakes, Mistake{"partial", s, doc})
		}
	}
	for _, f := range found {
		r.Findings++
		correct := false
		for _, s := range data {
			correct = correct || overlap(s, f) > 0
		}
		if !correct {
			r.Wrong++
			r.WrongByKind[f.Kind]++
			r.Mistakes = append(r.Mistakes, Mistake{"wrong", f, doc})
		}
	}
}

// Precision is the proportion of findings that were correct.
func (r *Result) Precision() float64 { return ratio(r.Findings-r.Wrong, r.Findings) }

// Recall is the proportion of data that was fully replaced.
func (r *Result) Recall() float64 { return ratio(r.Total.Protected, r.Total.Marked) }

// F1 is the harmonic mean of precision and recall.
func (r *Result) F1() float64 {
	p, c := r.Precision(), r.Recall()
	if p+c == 0 {
		return 0
	}
	return 2 * p * c / (p + c)
}

func ratio(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) / float64(total)
}

func overlap(a, b Span) int {
	start, end := a.Start, a.End
	if b.Start > start {
		start = b.Start
	}
	if b.End < end {
		end = b.End
	}
	if end < start {
		return 0
	}
	return end - start
}

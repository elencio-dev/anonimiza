// Package anonimiza replaces Brazilian personal data with reversible markers,
// without network access.
//
//	safe, session := anonimiza.Anonymize("CPF 529.982.247-25")
//	// safe == "CPF [CPF_1]"
//	original := session.Restore(safe)
//
// By default, detection relies on formats and check digits.
// WithContextDetection also looks for names and addresses, and WithKey replaces
// numbered markers with pseudonyms that are the same across sessions. Package
// protect applies all of this to an HTTP client.
//
// Detection reduces the risk of leaks, but does not guarantee that all personal
// data is removed.
package anonimiza

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// Kind identifies a category of personal data. Its value appears in markers, in
// Portuguese like the texts they are part of.
type Kind string

const (
	CPF   Kind = "CPF"
	CNPJ  Kind = "CNPJ"
	Email Kind = "EMAIL"
	Phone Kind = "TELEFONE"
	// Pix is a random Pix key (UUID v4). Other Pix keys are detected as CPF,
	// CNPJ, Email or Phone.
	Pix Kind = "PIX"

	// The kinds below are only detected using WithContextDetection.
	Name      Kind = "NOME"
	City      Kind = "CIDADE"
	Address   Kind = "ENDERECO"
	CEP       Kind = "CEP" // postal code
	RG        Kind = "RG"  // state-issued identity card
	BirthDate Kind = "NASCIMENTO"
	Card      Kind = "CARTAO"
)

// Markers look like [KIND_N], where KIND only has letters from A to Z and N is a
// number or, in pseudonyms, a hexadecimal code. reMarker only recognizes the
// shape: vault.byMarker decides whether a marker belongs to the session.
var reMarker = regexp.MustCompile(`\[[A-Z]+_[0-9A-F]+\]`)

func formatMarker(kind, code string) string { return "[" + kind + "_" + code + "]" }

// reAlteredMarker accepts the changes AI models usually make: lower case, a
// space instead of "_", Markdown backslashes and missing brackets. Without
// brackets, the rest must be exact, so as not to match ordinary words.
var reAlteredMarker = regexp.MustCompile(`\\?\[ ?([A-Za-z]{2,12})(?:\\?_|[ \-])([0-9A-Fa-f]{1,16}) ?\\?\]` +
	`|\b([A-Z]{2,12})\\?_([0-9A-F]{1,16})\b`)

// repairMarker undoes the changes in a marker matched by reAlteredMarker.
func repairMarker(match []string) string {
	// Only one of the alternatives in reAlteredMarker has text.
	return formatMarker(strings.ToUpper(match[1]+match[3]), strings.ToUpper(match[2]+match[4]))
}

// Session keeps, in memory only, the relation between markers and values. Use
// the same session throughout a conversation so that a repeated value always
// gets the same marker. It is safe for concurrent use.
type Session struct {
	mu            sync.RWMutex
	ignored       map[Kind]bool
	contextual    bool
	key           Key // empty in sessions with numbered markers
	withoutValues bool
	// stored is a function because fmt does not call Format on copies or
	// unexported fields, but does not print what a function captures either.
	stored func() *vault
	last   map[Kind]int
	total  map[Kind]int
	// reserved holds markers seen by Reserve, which must not be issued.
	reserved map[string]bool
}

type vault struct {
	byValue  map[datum]string
	byMarker map[string]string // empty value: known, but not stored
}

func emptyVault() func() *vault {
	v := &vault{map[datum]string{}, map[string]string{}}
	return func() *vault { return v }
}

type datum struct {
	kind  Kind
	value string
}

// Option configures a Session.
type Option func(*Session)

// Ignore turns off detection of the given kinds. Ignore(Pix) is useful for logs
// that use UUID v4 as request identifiers.
func Ignore(kinds ...Kind) Option {
	return func(s *Session) {
		for _, k := range kinds {
			s.ignored[k] = true
		}
	}
}

// NewSession creates an empty session.
func NewSession(options ...Option) *Session {
	s := &Session{
		ignored:  map[Kind]bool{},
		stored:   emptyVault(),
		last:     map[Kind]int{},
		total:    map[Kind]int{},
		reserved: map[string]bool{},
	}
	for _, o := range options {
		o(s)
	}
	if s.withoutValues && s.key.secret == nil {
		panic("anonimiza: Irreversible requires WithKey")
	}
	return s
}

// Anonymize processes a text in a new session.
func Anonymize(text string, options ...Option) (string, *Session) {
	s := NewSession(options...)
	return s.Anonymize(text), s
}

// Anonymize replaces the detected data with markers such as [CPF_1].
func (s *Session) Anonymize(text string) string {
	// Options do not change after NewSession, so detection, which is the slow
	// part, does not need the lock.
	findings := detect(text, s.ignored, s.contextual)
	if len(findings) == 0 {
		return text
	}

	// Markers already written in the text cannot be issued for other data.
	reserved := map[string]bool{}
	for _, m := range reAlteredMarker.FindAllStringSubmatch(text, -1) {
		reserved[repairMarker(m)] = true
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var b strings.Builder
	b.Grow(len(text))
	pos := 0
	for _, f := range findings {
		b.WriteString(text[pos:f.start])
		b.WriteString(s.marker(f.kind, text[f.start:f.end], reserved))
		pos = f.end
	}
	b.WriteString(text[pos:])
	return b.String()
}

func (s *Session) marker(k Kind, value string, reserved map[string]bool) string {
	if s.key.secret != nil {
		return s.pseudonym(k, value)
	}
	v := s.stored()
	d := datum{k, value}
	if m, ok := v.byValue[d]; ok {
		return m
	}
	for {
		s.last[k]++
		m := formatMarker(string(k), fmt.Sprint(s.last[k]))
		if reserved[m] || s.reserved[m] {
			continue
		}
		// strings.Clone avoids keeping the whole text alive in memory.
		d.value = strings.Clone(value)
		v.byValue[d] = m
		v.byMarker[m] = d.value
		s.total[k]++
		return m
	}
}

func (s *Session) pseudonym(k Kind, value string) string {
	v := s.stored()
	m := s.key.pseudonym(k, value)
	if _, ok := v.byMarker[m]; !ok {
		if s.withoutValues {
			value = ""
		}
		v.byMarker[m] = strings.Clone(value)
		s.total[k]++
	}
	return m
}

// Reserve keeps the session from issuing markers already written in the text for
// other data. Anonymize does this within a text. Use Reserve before anonymizing
// several texts that will be read together.
func (s *Session) Reserve(text string) {
	markers := reAlteredMarker.FindAllStringSubmatch(text, -1)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range markers {
		s.reserved[repairMarker(m)] = true
	}
}

// Restore replaces this session's markers with the original values. Unknown
// markers are left as they are.
func (s *Session) Restore(text string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stored == nil { // Session not created by NewSession
		return text
	}
	v := s.stored()
	return reMarker.ReplaceAllStringFunc(text, func(m string) string {
		if value := v.byMarker[m]; value != "" {
			return value
		}
		return m
	})
}

// RestoreResponse is like Restore, but also recognizes slightly altered markers,
// such as [cpf 1], \[CPF\_1\] and CPF_1. Use it on text written by an AI.
func (s *Session) RestoreResponse(text string) string {
	return reAlteredMarker.ReplaceAllStringFunc(text, func(m string) string {
		marker := repairMarker(reAlteredMarker.FindStringSubmatch(m))
		if value := s.Restore(marker); value != marker {
			return value
		}
		return m
	})
}

// Counts reports how many distinct values of each kind were found.
func (s *Session) Counts() map[Kind]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c := make(map[Kind]int, len(s.total))
	for k, n := range s.total {
		c[k] = n
	}
	return c
}

// Discard makes the session forget the original values. Markers already issued
// can no longer be restored and are not reused. The session remains usable.
//
// Memory is freed by the garbage collector, without being overwritten.
func (s *Session) Discard() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stored = emptyVault()
	s.total = map[Kind]int{}
}

// Format keeps the original values out of logs written with package fmt.
func (s *Session) Format(f fmt.State, _ rune) {
	if s == nil {
		fmt.Fprint(f, "anonimiza.Session(nil)")
		return
	}
	fmt.Fprintf(f, "anonimiza.Session%v", s.Counts())
}

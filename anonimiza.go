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
	"strconv"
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

// reLiteralMarker finds the numbered markers that reAlteredMarker would match, plus
// names stuck to other characters: replacing the data next to them could turn them
// into a match.
var reLiteralMarker = regexp.MustCompile(`\[ ?([A-Za-z]{2,12})(?:\\?_|[ \-])([0-9]{1,16}) ?\\?\]` +
	`|([A-Z]{2,12})\\?_([0-9]{1,16})`)

// repairMarker undoes the changes in a marker matched by reAlteredMarker.
func repairMarker(match []string) string {
	// Only one of the alternatives in reAlteredMarker has text.
	return formatMarker(strings.ToUpper(match[1]+match[3]), strings.ToUpper(match[2]+match[4]))
}

// Session keeps, in memory only, the relation between markers and values. Use
// the same session throughout a conversation so that a repeated value always
// gets the same marker. It is safe for concurrent use.
//
// The zero value is a session without options, ready to use. A Session must not be
// copied after first use.
type Session struct {
	settings settings // does not change after NewSession
	mu       sync.RWMutex
	// stored is a function because fmt does not call Format on copies or
	// unexported fields, but does not print what a function captures either.
	stored func() *vault
	last   map[Kind]int
	total  map[Kind]int
	// reserved holds the numbers above last already written in texts as markers,
	// which must not be issued.
	reserved map[literal]bool
}

type vault struct {
	byValue  map[datum]string
	byMarker map[string]string // empty value: known, but not stored
}

func emptyVault() func() *vault {
	v := &vault{map[datum]string{}, map[string]string{}}
	return func() *vault { return v }
}

type literal struct {
	kind   Kind
	number int
}

type datum struct {
	kind  Kind
	value string
}

// settings is what options change.
type settings struct {
	ignored       map[Kind]bool
	contextual    bool
	key           Key // empty in sessions with numbered markers
	withoutValues bool
}

// Option configures a Session when it is created.
type Option func(*settings)

// Ignore turns off detection of the given kinds. Ignore(Pix) is useful for logs
// that use UUID v4 as request identifiers.
func Ignore(kinds ...Kind) Option {
	return func(s *settings) {
		for _, k := range kinds {
			s.ignored[k] = true
		}
	}
}

// NewSession creates an empty session.
func NewSession(options ...Option) *Session {
	s := &Session{settings: settings{ignored: map[Kind]bool{}}}
	for _, o := range options {
		o(&s.settings)
	}
	if s.settings.withoutValues && s.settings.key.secret == nil {
		panic("anonimiza: Irreversible requires WithKey")
	}
	return s
}

// lock gives exclusive access to the session, creating its maps on first use.
func (s *Session) lock() {
	s.mu.Lock()
	if s.last == nil {
		s.stored = emptyVault()
		s.last = map[Kind]int{}
		s.total = map[Kind]int{}
		s.reserved = map[literal]bool{}
	}
}

// Anonymize processes a text in a new session.
func Anonymize(text string, options ...Option) (string, *Session) {
	s := NewSession(options...)
	return s.Anonymize(text), s
}

// Anonymize replaces the detected data with markers such as [CPF_1]. Markers that
// the text already has are kept, and the session does not issue them for other data.
func (s *Session) Anonymize(text string) string {
	s.Reserve(text)
	// Settings do not change, so detection, which is the slow part, does not need
	// the lock.
	findings := detect(text, s.settings.ignored, s.settings.contextual)
	if len(findings) == 0 {
		return text
	}

	s.lock()
	defer s.mu.Unlock()

	var b strings.Builder
	b.Grow(len(text))
	pos := 0
	for _, f := range findings {
		b.WriteString(text[pos:f.start])
		b.WriteString(s.marker(f.kind, text[f.start:f.end]))
		pos = f.end
	}
	b.WriteString(text[pos:])
	return b.String()
}

func (s *Session) marker(k Kind, value string) string {
	if s.settings.key.secret != nil {
		return s.pseudonym(k, value)
	}
	v := s.stored()
	d := datum{k, value}
	if m, ok := v.byValue[d]; ok {
		return m
	}
	for {
		s.last[k]++
		if l := (literal{k, s.last[k]}); s.reserved[l] {
			delete(s.reserved, l) // the number has passed
			continue
		}
		m := formatMarker(string(k), strconv.Itoa(s.last[k]))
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
	m := s.settings.key.pseudonym(k, value)
	if _, ok := v.byMarker[m]; !ok {
		if s.settings.withoutValues {
			value = ""
		}
		v.byMarker[m] = strings.Clone(value)
		s.total[k]++
	}
	return m
}

// Reserve keeps the session from issuing markers already written in the text for
// other data. Anonymize does this for the texts it receives. Use Reserve before
// anonymizing several texts that will be read together, so that the first ones do
// not get a marker written in the last.
//
// It has no effect on sessions using WithKey, whose markers depend on the data.
func (s *Session) Reserve(text string) {
	if s.settings.key.secret != nil || !strings.ContainsAny(text, "[_") {
		return
	}
	markers := reLiteralMarker.FindAllStringSubmatch(text, -1)
	if len(markers) == 0 {
		return
	}
	s.lock()
	defer s.mu.Unlock()
	for _, m := range markers {
		k := Kind(strings.ToUpper(m[1] + m[3])) // only one of them has text
		digits := m[2] + m[4]
		n, err := strconv.Atoi(digits)
		// The rest would never be issued: other names, 01 and numbers already passed.
		if err == nil && knownKinds[k] && digits[0] != '0' && n > s.last[k] {
			s.reserved[literal{k, n}] = true
		}
	}
}

// Restore replaces this session's markers with the original values. Unknown
// markers are left as they are.
func (s *Session) Restore(text string) string {
	return s.replace(reMarker, text, func(m string) (string, string) { return m, "" })
}

// RestoreResponse is like Restore, but also recognizes slightly altered markers,
// such as [cpf 1], \[CPF\_1\] and CPF_1. Use it on text written by an AI.
func (s *Session) RestoreResponse(text string) string {
	return s.replace(reAlteredMarker, text, func(m string) (marker, before string) {
		// A backslash before "[" only belongs to the marker if there is another
		// before "_" or "]". Otherwise it is part of the text, as in C:\[EMAIL_1].
		if strings.LastIndex(m, `\`) == 0 {
			before = `\`
		}
		return repairMarker(reAlteredMarker.FindStringSubmatch(m)), before
	})
}

// replace restores the stretches matched by re. For each one, read returns the
// marker and the text to keep before the value.
func (s *Session) replace(re *regexp.Regexp, text string, read func(string) (marker, before string)) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.stored == nil { // nothing was anonymized
		return text
	}
	v := s.stored()
	return re.ReplaceAllStringFunc(text, func(m string) string {
		marker, before := read(m)
		if value := v.byMarker[marker]; value != "" {
			return before + value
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
// With WithKey, the marker depends on the data: if the same data is anonymized
// again, its earlier markers can be restored again.
//
// Memory is freed by the garbage collector, without being overwritten.
func (s *Session) Discard() {
	s.lock()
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

package anonimiza

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

type finding struct {
	kind       Kind
	start, end int
}

type detector struct {
	kind       Kind
	contextual bool // only applies to sessions using WithContextDetection
	// requires lists characters, at least one of which is in every candidate.
	// If the text has none of them, the search is skipped. Empty never skips.
	requires string
	// re finds the candidates. If it has a group, only the group is the data, and
	// what comes before it is the trigger.
	re *regexp.Regexp
	// trim returns the length of the usable part of the candidate. Optional.
	trim func(candidato string) int
	// accept decides whether the candidate text[i:f] really is personal data.
	accept func(text string, i, f int) bool
	// scan replaces all of the above when an expression is not enough.
	// accepted holds what the detectors before it found.
	scan func(text string, pos, limit int, accepted []finding) []finding
}

// sep covers space, dot and hyphen, plus the variants that come from copying out
// of messaging apps and editors (no-break space, no-break hyphen and en dash).
const sep = `[ .\-\x{00A0}\x{2011}\x{2013}]`

const digits = "0123456789"

// The order sets the priority when two patterns compete for the same stretch.
var detectors = concat([]detector{
	{kind: Email, requires: "@",
		re:     regexp.MustCompile(`[\p{L}\p{M}\p{N}._%+\-]+@(?:[\p{L}\p{N}][\p{L}\p{M}\p{N}\-]*\.)+\p{L}[\p{L}\p{M}]+`),
		accept: func(string, int, int) bool { return true }},
	{kind: Pix, requires: "-",
		re:     regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`),
		accept: isolatedAnd(isAlnum, anything)},
}, announcedDetectors, []detector{
	cardDetector, // before phones, which could match part of the number
	{kind: CNPJ, requires: digits,
		re:     regexp.MustCompile(`[0-9]{2}` + sep + `?[0-9]{3}` + sep + `?[0-9]{3}[/ ]?[0-9]{4}` + sep + `?[0-9]{2}`),
		accept: isolatedAnd(isDigit, acceptCNPJ)},
	{kind: CNPJ, requires: digits,
		re:     regexp.MustCompile(`[0-9A-Za-z]{2}\.?[0-9A-Za-z]{3}\.?[0-9A-Za-z]{3}/?[0-9A-Za-z]{4}-?[0-9]{2}`),
		accept: isolatedAnd(isAlnum, acceptCNPJ)},
	{kind: CPF, requires: digits,
		re: regexp.MustCompile(`[0-9]{3}` + sep + `?[0-9]{3}` + sep + `?[0-9]{3}[ .\-/\x{00A0}\x{2011}\x{2013}]?[0-9]{2}`),
		accept: func(t string, i, f int) bool {
			// After the word CPF, the check digits may be wrong.
			return isolated(t, i, f, isDigit) && (acceptCPF(t[i:f]) || comesAfter(reCPFBefore, t, i))
		}},
	{kind: Phone, requires: digits,
		re:     regexp.MustCompile(`(?:\+?55` + sep + `?)?(?:\(0?[0-9]{2}\)|0?[0-9]{2})` + sep + `?(?:9` + sep + `?[0-9]{4}|[2-5][0-9]{3})` + sep + `?[0-9]{4}`),
		accept: acceptPhone},
	// Mobile without area code: only with a hyphen, to avoid matching other numbers.
	{kind: Phone, requires: digits,
		re:     regexp.MustCompile(`9[0-9]{4}[\-\x{2011}\x{2013}][0-9]{4}`),
		accept: isolatedAnd(isDigit, anything)},
	// After a word such as "tel", the area code and the hyphen may be missing.
	{kind: Phone, requires: digits,
		re: regexp.MustCompile(`(?:0?[1-9][0-9]` + sep + `?)?9?[2-9][0-9]{3}` + sep + `?[0-9]{4}`),
		accept: func(t string, i, f int) bool {
			return isolated(t, i, f, isDigit) && comesAfter(rePhoneBefore, t, i)
		}},
}, contextDetectors)

func concat(lists ...[]detector) []detector {
	var all []detector
	for _, l := range lists {
		all = append(all, l...)
	}
	return all
}

// knownKinds holds every kind that sessions issue markers for.
var knownKinds = func() map[Kind]bool {
	kinds := map[Kind]bool{}
	for _, d := range detectors {
		kinds[d.kind] = true
	}
	return kinds
}()

func detect(text string, s *settings) []finding {
	accepted := s.custom(text)
	for _, d := range detectors {
		if s.ignored[d.kind] || d.contextual && !s.contextual {
			continue
		}
		if d.requires != "" && !strings.ContainsAny(text, d.requires) {
			continue
		}
		// Only searches the gaps between findings of higher priority.
		var found []finding
		pos := 0
		for _, a := range accepted {
			found = d.search(found, text, pos, a.start, accepted)
			pos = a.end
		}
		found = d.search(found, text, pos, len(text), accepted)

		accepted = append(accepted, found...)
		sort.Slice(accepted, func(a, b int) bool { return accepted[a].start < accepted[b].start })
	}
	if s.contextual && !s.ignored[Name] {
		accepted = append(accepted, repeatedNames(text, accepted)...)
		sort.Slice(accepted, func(a, b int) bool { return accepted[a].start < accepted[b].start })
	}
	return s.outsidePseudonyms(text, accepted)
}

var rePseudonym = regexp.MustCompile(`\[([A-Z]{2,12})_([0-9A-F]{16})\]`)

// outsidePseudonyms removes the findings that are part of a pseudonym already written.
// A code with digits only is not trusted, since it may be a card.
func (s *settings) outsidePseudonyms(text string, found []finding) []finding {
	if len(found) == 0 || !strings.Contains(text, "_") {
		return found
	}
	kept, n := found[:0], 0
	for _, m := range rePseudonym.FindAllStringSubmatchIndex(text, -1) {
		k := Kind(text[m[2]:m[3]])
		if !knownKinds[k] && !s.hasPattern(k) || !strings.ContainsAny(text[m[4]:m[5]], "ABCDEF") {
			continue
		}
		for ; n < len(found) && found[n].start < m[4]; n++ {
			kept = append(kept, found[n])
		}
		for n < len(found) && found[n].end <= m[5] {
			n++
		}
	}
	return append(kept, found[n:]...)
}

// search appends to found the findings in text[pos:limit].
func (d detector) search(found []finding, text string, pos, limit int, accepted []finding) []finding {
	if d.scan != nil {
		return append(found, d.scan(text, pos, limit, accepted)...)
	}
	for pos < limit {
		m := d.re.FindStringSubmatchIndex(text[pos:limit])
		if m == nil {
			break
		}
		start, i, f := pos+m[0], pos+m[0], pos+m[1]
		if len(m) > 2 {
			i, f = pos+m[2], pos+m[3]
		}
		if d.trim != nil {
			f = i + d.trim(text[i:f])
		}
		attached := start < i && start > 0 && isAlnum(text[start-1])
		if f == i || attached || !d.accept(text, i, f) {
			_, n := utf8.DecodeRuneInString(text[start:])
			pos = start + n
			continue
		}
		found = append(found, finding{d.kind, i, f})
		pos = f
	}
	return found
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isASCIIAlnum(c byte) bool {
	return isDigit(c) || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// isAlnum treats every non-ASCII byte as part of a letter.
func isAlnum(c byte) bool { return isASCIIAlnum(c) || c >= 0x80 }

// isolated reports whether the stretch does not touch characters of the class.
func isolated(t string, i, f int, class func(byte) bool) bool {
	return (i == 0 || !class(t[i-1])) && (f == len(t) || !class(t[f]))
}

// isolatedAnd accepts a stretch that is isolated from the class and valid.
func isolatedAnd(class func(byte) bool, valid func(string) bool) func(string, int, int) bool {
	return func(t string, i, f int) bool { return isolated(t, i, f, class) && valid(t[i:f]) }
}

func anything(string) bool { return true }

func only(s string, class func(byte) bool) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if class(s[i]) {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func allEqual(s string) bool { return strings.Count(s, s[:1]) == len(s) }

var (
	reMaskedCPF  = regexp.MustCompile(`^[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}$`)
	reMaskedCNPJ = regexp.MustCompile(`^[0-9A-Za-z]{2}\.[0-9A-Za-z]{3}\.[0-9A-Za-z]{3}/[0-9A-Za-z]{4}-[0-9]{2}$`)
)

// Fully masked data is hidden even if the check digit is wrong: a mistyped CPF may
// still identify someone.
func acceptCPF(s string) bool {
	return reMaskedCPF.MatchString(s) || validCPF(only(s, isDigit))
}

func acceptCNPJ(s string) bool {
	return reMaskedCNPJ.MatchString(s) || validCNPJ(strings.ToUpper(only(s, isASCIIAlnum)))
}

func validCPF(s string) bool {
	return len(s) == 11 && !allEqual(s) &&
		s[9] == checkDigit(s[:9], 11) && s[10] == checkDigit(s[:10], 11)
}

// validCNPJ accepts the numeric and alphanumeric formats. In both, each character
// is worth its ASCII code minus 48.
func validCNPJ(s string) bool {
	return len(s) == 14 && !allEqual(s) &&
		s[12] == checkDigit(s[:12], 9) && s[13] == checkDigit(s[:13], 9)
}

// checkDigit computes the modulo 11 digit, with weights growing from right to left
// starting at 2 and restarting after maxWeight.
func checkDigit(s string, maxWeight int) byte {
	sum, weight := 0, 2
	for i := len(s) - 1; i >= 0; i-- {
		sum += int(s[i]-'0') * weight
		if weight++; weight > maxWeight {
			weight = 2
		}
	}
	if r := sum % 11; r >= 2 {
		return byte('0' + 11 - r)
	}
	return '0'
}

const areaCodes = " 11 12 13 14 15 16 17 18 19 21 22 24 27 28 31 32 33 34 35 37 38 " +
	"41 42 43 44 45 46 47 48 49 51 53 54 55 61 62 63 64 65 66 67 68 69 " +
	"71 73 74 75 77 79 81 82 83 84 85 86 87 88 89 91 92 93 94 95 96 97 98 99 "

// withoutPrefixes removes the country code of Brazil and the long-distance zero.
func withoutPrefixes(digits string) (number string, hasCountry bool) {
	hasCountry = len(digits) >= 12 && strings.HasPrefix(digits, "55")
	if hasCountry {
		digits = digits[2:]
	}
	return strings.TrimPrefix(digits, "0"), hasCountry
}

// These match the words that announce a number, at the end of what comes before it.
// Looking for the number first is much faster than looking for the words.
var (
	reCPFBefore   = regexp.MustCompile(`(?:^|[^\p{L}\p{N}])(?i:cpf(?:/mf)?)` + number + `$`)
	rePhoneBefore = regexp.MustCompile(`(?:^|[^\p{L}\p{N}])(?i:(?:tel(?:efone)?|fone|fixo|celular|cel|whats(?:app)?|zap)(?: fixo| é)?)` + number + `$`)
)

func comesAfter(re *regexp.Regexp, t string, i int) bool {
	return re.MatchString(t[max(0, i-40):i])
}

// reCodeBefore matches words that announce a number that is not a phone.
var reCodeBefore = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])(?:pedido|protocolo|processo|nota fiscal|nf-?e?|boleto|rastreio|código|codigo|chamado|` +
	`fatura|lote|série|serie|order|ticket)(?:[ ]n[º°o]\.?)?["']?[ :=#]{1,3}["']?$`)

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func acceptPhone(t string, i, f int) bool {
	if !isolated(t, i, f, isDigit) {
		return false
	}
	// Decimal part of a number, such as 0.11987654321.
	if i >= 2 && t[i-1] == '.' && isDigit(t[i-2]) {
		return false
	}
	d := only(t[i:f], isDigit)
	unformatted := len(d) == f-i
	d, hasCountry := withoutPrefixes(d)
	if len(d) < 10 || !strings.Contains(areaCodes, " "+d[:2]+" ") {
		return false
	}
	if unformatted && !hasCountry && comesAfter(reCodeBefore, t, i) {
		return false
	}
	// Ten unformatted digits are usually timestamps or codes.
	return len(d) == 11 || hasCountry || !unformatted
}

package anonimiza

import (
	"regexp"
	"sort"
)

type pattern struct {
	kind Kind
	re   *regexp.Regexp
}

var reKind = regexp.MustCompile(`^[A-Z]{2,12}$`)

// WithPattern also replaces what the expression matches, for data that only your
// texts have, such as a registration number:
//
//	anonimiza.WithPattern("MATRICULA", regexp.MustCompile(`\bM-([0-9]{6})\b`))
//
// If the expression has a group, only the first group is replaced. The kind appears
// in the marker and may be one of the library's. Patterns come before the library's
// detection, in the order given.
//
// It panics if the kind does not have from 2 to 12 letters from A to Z, since its
// markers would not be recognized.
func WithPattern(kind Kind, re *regexp.Regexp) Option {
	if !reKind.MatchString(string(kind)) {
		panic("anonimiza: a kind must have from 2 to 12 letters from A to Z")
	}
	if re == nil {
		panic("anonimiza: WithPattern requires an expression")
	}
	return func(s *settings) { s.patterns = append(s.patterns, pattern{kind, re}) }
}

func (s *settings) hasPattern(k Kind) bool {
	for _, p := range s.patterns {
		if p.kind == k {
			return true
		}
	}
	return false
}

// custom returns the findings of the patterns, in the order of the text.
func (s *settings) custom(text string) []finding {
	var accepted []finding
	for _, p := range s.patterns {
		if s.ignored[p.kind] {
			continue
		}
		var found []finding
		for _, m := range p.re.FindAllStringSubmatchIndex(text, -1) {
			i, f := m[0], m[1]
			if len(m) > 2 && m[2] >= 0 {
				i, f = m[2], m[3]
			}
			if i < f && !overlaps(accepted, i, f) {
				found = append(found, finding{p.kind, i, f})
			}
		}
		accepted = append(accepted, found...)
		sort.Slice(accepted, func(a, b int) bool { return accepted[a].start < accepted[b].start })
	}
	return accepted
}

// overlaps reports whether text[i:f] touches a finding. They are sorted.
func overlaps(findings []finding, i, f int) bool {
	n := sort.Search(len(findings), func(n int) bool { return findings[n].end > i })
	return n < len(findings) && findings[n].start < f
}

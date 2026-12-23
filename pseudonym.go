package anonimiza

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	minKeyBytes = 32 // bytes
	// 64 bits make the chance of two people sharing a pseudonym negligible, even
	// with millions of records. See docs/adr/0001.
	pseudonymBytes = 8
)

// Key is the secret that determines pseudonyms. It is not shown when printed.
// Whoever has it can find short data, such as CPF and phone, by trial and error.
type Key struct {
	// fmt does not call Format on unexported fields of other structs, but does not
	// print what a function captures either.
	secret func() []byte
}

// NewKey creates a Key from at least 32 random bytes.
func NewKey(secret []byte) (Key, error) {
	if len(secret) < minKeyBytes {
		return Key{}, errors.New("anonimiza: key must have at least 32 bytes")
	}
	clone := append([]byte(nil), secret...)
	return Key{func() []byte { return clone }}, nil
}

// Derive returns another key, that depends on this one and on the scope. Give each
// customer or purpose its own, so that records of different scopes cannot be matched:
//
//	anonimiza.WithKey(key.Derive("customer-42"))
//
// The same scope always returns the same key. It panics if the key does not come from
// NewKey.
func (c Key) Derive(scope string) Key {
	if c.secret == nil {
		panic("anonimiza: empty key; use NewKey")
	}
	// Pseudonyms start with a kind in capital letters, so they never match this.
	h := hmac.New(sha256.New, c.secret())
	h.Write([]byte("anonimiza/derive:" + scope))
	derived := h.Sum(nil)
	return Key{func() []byte { return derived }}
}

// Format keeps the secret out of logs written with package fmt.
func (Key) Format(f fmt.State, _ rune) { fmt.Fprint(f, "anonimiza.Key(hidden)") }

// WithKey replaces numbered markers with pseudonyms, such as
// [CPF_0A1B2C3D4E5F6071], computed with HMAC-SHA256. The same data gets the same
// pseudonym in any session with the same key, even if punctuation, case or accents
// differ. Restore therefore returns the first spelling seen in the session.
//
// It panics if the key does not come from NewKey.
func WithKey(c Key) Option {
	if c.secret == nil {
		panic("anonimiza: empty key; use NewKey")
	}
	return func(s *settings) { s.key = c }
}

// Irreversible keeps the session from storing the original values. It requires
// WithKey: without it, NewSession panics.
func Irreversible() Option {
	return func(s *settings) { s.withoutValues = true }
}

// pseudonym is part of the public contract: any change here or in normalize changes
// pseudonyms already recorded. See docs/adr/0004.
func (c Key) pseudonym(t Kind, value string) string {
	h := hmac.New(sha256.New, c.secret())
	fmt.Fprintf(h, "%s:%s", t, normalize(t, value))
	return formatMarker(string(t), fmt.Sprintf("%X", h.Sum(nil)[:pseudonymBytes]))
}

// normalize gives different spellings of the same data a single form.
func normalize(t Kind, value string) string {
	switch t {
	case CPF, CEP, Card, PIS, CNH, VoterID:
		return only(value, isDigit)
	case CNPJ, RG, Plate, Account, Passport:
		return strings.ToUpper(only(value, isASCIIAlnum))
	case Phone:
		number, _ := withoutPrefixes(only(value, isDigit))
		return number
	case BirthDate:
		return isoDate(value)
	case Name, City, Address:
		return withoutAccents.Replace(strings.ToLower(strings.Join(strings.Fields(value), " ")))
	default:
		return strings.ToLower(value)
	}
}

// withoutAccents expects lower case text, with composed or decomposed accents.
var withoutAccents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "é", "e", "ê", "e", "è", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ý", "y", "ÿ", "y", "ç", "c", "ñ", "n",
	"\u0300", "", "\u0301", "", "\u0302", "", "\u0303", "", "\u0308", "", "\u030a", "", "\u0327", "",
	"'", "", "’", "")

var (
	reNumber = regexp.MustCompile(`[0-9]+`)
	months   = strings.Fields("jan fev mar abr mai jun jul ago set out nov dez")
)

// isoDate gives the formats accepted by BirthDate a single form. Two-digit years
// are kept, since the century is ambiguous.
func isoDate(value string) string {
	n := reNumber.FindAllString(value, -1)
	if len(n) == 2 { // day and year, with the month spelled out
		lower := strings.ToLower(value)
		for i, m := range months {
			if strings.Contains(lower, " "+m) {
				n = []string{n[0], strconv.Itoa(i + 1), n[1]}
				break
			}
		}
	}
	if len(n) != 3 {
		return strings.ToLower(value)
	}
	if len(n[0]) == 4 {
		n[0], n[2] = n[2], n[0]
	}
	return n[2] + "-" + twoDigits(n[1]) + "-" + twoDigits(n[0])
}

// twoDigits does not use %02s, whose zeros package fmt does not document.
func twoDigits(n string) string {
	if len(n) == 1 {
		return "0" + n
	}
	return n
}

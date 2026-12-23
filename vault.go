package anonimiza

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
)

// vault relates markers and values. Values are bytes, and not strings, so that they
// can be overwritten, and are looked up by a digest instead of a copy.
type vault struct {
	salt     []byte // makes digests useless outside this vault
	byValue  map[[sha256.Size]byte]string
	byMarker map[string][]byte // empty value: known, but not stored
}

func newVault() *vault {
	v := &vault{make([]byte, sha256.Size), map[[sha256.Size]byte]string{}, map[string][]byte{}}
	if _, err := rand.Read(v.salt); err != nil {
		panic("anonimiza: no source of random numbers: " + err.Error())
	}
	return v
}

// hidden returns a function because fmt does not call Format on copies or unexported
// fields, but does not print what a function captures either.
func (v *vault) hidden() func() *vault { return func() *vault { return v } }

func (v *vault) digest(k Kind, value string) (d [sha256.Size]byte) {
	h := hmac.New(sha256.New, v.salt)
	h.Write([]byte(k))
	h.Write([]byte{':'})
	h.Write([]byte(value))
	h.Sum(d[:0])
	return d
}

// erase overwrites the values. Nobody else may be using the vault.
func (v *vault) erase() {
	for _, value := range v.byMarker {
		for i := range value {
			value[i] = 0
		}
	}
	for i := range v.salt {
		v.salt[i] = 0
	}
}

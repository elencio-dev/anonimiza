package anonimiza

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestDiscardForgetsValues(t *testing.T) {
	s := NewSession()
	safe := s.Anonymize("ana@x.com")
	s.Discard()
	if got := s.Restore(safe); got != "[EMAIL_1]" {
		t.Errorf("value still restorable after discard: %q", got)
	}
	if n := len(s.Counts()); n != 0 {
		t.Errorf("counts with %d kinds after discard", n)
	}
}

func TestDiscardDoesNotReuseMarkers(t *testing.T) {
	s := NewSession()
	s.Anonymize("ana@x.com")
	s.Discard()
	if got := s.Anonymize("bia@x.com"); got != "[EMAIL_2]" {
		t.Errorf("got %q; an old marker would point to someone else", got)
	}
}

func TestDiscardDuringUse(t *testing.T) {
	s := NewSession()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			s.Restore(s.Anonymize(fmt.Sprintf("u%d@x.com", i)))
		}(i)
		go func() {
			defer wg.Done()
			s.Discard()
		}()
	}
	wg.Wait()
}

// Package fmt does not call Format on unexported fields or copies.
func TestEmbeddedSessionDoesNotLeakInLogs(t *testing.T) {
	_, s := Anonymize("ana.prado@empresa.com")
	clone := reflect.ValueOf(s).Elem() // avoids the vet warning about copying the lock
	for _, v := range []any{struct{ inner *Session }{s}, clone} {
		for _, f := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d", "%q"} {
			if out := fmt.Sprintf(f, v); strings.Contains(out, "ana.prado") || strings.Contains(out, "616e612e707261646f") {
				t.Errorf("%s leaked: %s", f, out)
			}
		}
	}
}

// AI models often drop the brackets, above all in tool arguments.
func TestRestoreResponseWithoutBrackets(t *testing.T) {
	s := NewSession()
	s.Anonymize("529.982.247-25 a@b.com")
	for text, want := range map[string]string{
		"CPF_1":                     "529.982.247-25",
		"*EMAIL_1*, (CPF_1).":       "*a@b.com*, (529.982.247-25).",
		`EMAIL\_1`:                  "a@b.com",
		"CPF_12 CPF_2 CPF_1A":       "CPF_12 CPF_2 CPF_1A",
		"cpf_1 X_CPF_1 CPF_1_X":     "cpf_1 X_CPF_1 CPF_1_X",
		"CPF 1, CPF-1, CPF1":        "CPF 1, CPF-1, CPF1",
		"[CPF_1] CPF_1 \\[CPF_1\\]": "529.982.247-25 529.982.247-25 529.982.247-25",
	} {
		if got := s.RestoreResponse(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
	if got := s.Restore("CPF_1"); got != "CPF_1" {
		t.Errorf("Restore must only accept exact markers, got %q", got)
	}
}

func TestPseudonymWithoutBrackets(t *testing.T) {
	key, err := NewKey([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession(WithKey(key))
	bare := strings.Trim(s.Anonymize("a@b.com"), "[]")
	if got := s.RestoreResponse(bare); got != "a@b.com" {
		t.Errorf("got %q", got)
	}
}

// A name such as CPF_1 already in the text must not start to mean someone.
func TestNameEqualToMarkerIsNotIssued(t *testing.T) {
	text := "coluna CPF_1: 529.982.247-25"
	safe, s := Anonymize(text)
	if want := "coluna CPF_1: [CPF_2]"; safe != want {
		t.Errorf("got %q, want %q", safe, want)
	}
	if got := s.RestoreResponse(safe); got != text {
		t.Errorf("got %q, want %q", got, text)
	}
}

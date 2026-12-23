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

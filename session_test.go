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
		`\[CPF\_1] \[CPF_1]`:        `529.982.247-25 \529.982.247-25`,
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

// [EMAIL_1 may be the start of [EMAIL_12], cut by a limit of tokens.
func TestCutMarkerIsNotRestored(t *testing.T) {
	s := NewSession()
	s.Anonymize("ana@x.com")
	for in, want := range map[string]string{
		"a [EMAIL_1": "a [EMAIL_1", `EMAIL_1 \[EMAIL\_1`: `ana@x.com \[EMAIL\_1`, "[EMAIL_1 b": "[ana@x.com b", "a EMAIL_1": "a ana@x.com",
	} {
		if got := s.RestoreResponse(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
		st := s.Stream()
		if got := st.Write(in) + st.Flush(); got != want {
			t.Errorf("%q in a stream: got %q, want %q", in, got, want)
		}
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

// Someone may write [CPF_1] before the session issues it. Restoring that text must
// not show another person's data.
func TestLiteralMarkerInAnEarlierTextIsNotIssued(t *testing.T) {
	s := NewSession()
	literals := []string{"veja [CPF_1]", "ana@x.com, veja [CPF_2] e [cpf 3]", "coluna CPF_4"}
	safe := make([]string, len(literals))
	for i, text := range literals {
		safe[i] = s.Anonymize(text)
	}
	if got := s.Anonymize("529.982.247-25"); got != "[CPF_5]" {
		t.Errorf("got %q, want the first marker that nobody wrote", got)
	}
	for i, text := range literals {
		if got := s.RestoreResponse(safe[i]); got != text {
			t.Errorf("got %q, want %q", got, text)
		}
	}
}

func TestRestoreResponseReturnsTheExactText(t *testing.T) {
	for _, text := range []string{
		`C:\ana@x.com`,
		`\52998224725\]`,
		"52998224725CPF_1",
		"AB_52998224725CPF_1",
		"[CPF_52998224725]",
	} {
		safe, s := Anonymize(text)
		if got := s.RestoreResponse(safe); got != text {
			t.Errorf("%q became %q and was restored as %q", text, safe, got)
		}
	}
}

// Names such as ORDER_1001 are common in logs. Keeping them would make the memory of
// a long-lived session grow forever, even with Discard.
func TestSessionOnlyKeepsNamesItCouldIssue(t *testing.T) {
	s := NewSession()
	for i := 1; i <= 50; i++ {
		s.Anonymize(fmt.Sprintf("ORDER_%d [EMAIL_%d] CPF_0%d u%d@x.com", i, i, i, i))
	}
	if n := len(s.reserved); n != 0 {
		t.Errorf("%d names kept", n)
	}
}

func TestZeroSession(t *testing.T) {
	for name, use := range map[string]func(*Session){
		"Anonymize":       func(*Session) {},
		"Reserve":         func(s *Session) { s.Reserve("[CPF_9]") },
		"Restore":         func(s *Session) { s.Restore("[CPF_1]") },
		"RestoreResponse": func(s *Session) { s.RestoreResponse("[CPF_1]") },
		"Counts":          func(s *Session) { s.Counts() },
		"Discard":         func(s *Session) { s.Discard() },
	} {
		t.Run(name, func(t *testing.T) {
			var s Session
			use(&s)
			safe := s.Anonymize("a@b.com")
			if safe != "[EMAIL_1]" || s.Restore(safe) != "a@b.com" {
				t.Errorf("got %q, restored as %q", safe, s.Restore(safe))
			}
		})
	}
}

// Goroutines that share a session agree on the marker of each value, even while
// others write literal markers.
func TestConcurrentUseIsConsistent(t *testing.T) {
	const goroutines, values = 16, 40
	s := NewSession()
	var got [goroutines][values]string
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < values; i++ {
				v := (i + g) % values
				got[g][v] = s.Anonymize(fmt.Sprintf("u%d@x.com", v))
				s.Reserve(fmt.Sprintf("[EMAIL_%d]", 1000+i))
				s.Counts()
			}
		}(g)
	}
	wg.Wait()
	owner := map[string]int{}
	for v, marker := range got[0] {
		if other, ok := owner[marker]; ok {
			t.Errorf("values %d and %d share %s", v, other, marker)
		}
		owner[marker] = v
		if want := fmt.Sprintf("u%d@x.com", v); s.Restore(marker) != want {
			t.Errorf("%s restored as %q, want %q", marker, s.Restore(marker), want)
		}
		for g := range got {
			if got[g][v] != marker {
				t.Errorf("value %d is %s and %s", v, marker, got[g][v])
			}
		}
	}
	if n := s.Counts()[Email]; n != values {
		t.Errorf("count = %d, want %d", n, values)
	}
}

// While values are discarded, a marker either stays or returns its own value.
func TestDiscardNeverMixesValues(t *testing.T) {
	s := NewSession()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				value := fmt.Sprintf("u%d-%d@x.com", g, i)
				safe := s.Anonymize(value)
				if i%10 == 0 {
					s.Discard()
				}
				if got := s.Restore(safe); got != safe && got != value {
					t.Errorf("%q restored as %q", value, got)
				}
			}
		}(g)
	}
	wg.Wait()
}

// The AI may repeat the text, so restoring its response must be exact too.
func FuzzConversation(f *testing.F) {
	f.Add("veja [CPF_1]", "CPF 529.982.247-25", false)
	f.Add(`C:\ana@x.com CPF\_1`, "52998224725CPF_1", true)
	f.Add("Cliente João Silva mora em Campinas", "[nome 1] ligou para (11) 98765-4321", true)
	f.Fuzz(func(t *testing.T, first, second string, contextual bool) {
		s := NewSession()
		if contextual {
			s = NewSession(WithContextDetection())
		}
		a := s.Anonymize(first)
		// Only the first text is checked: the second may quote its markers, as chat
		// history does, and those are restored.
		s.Anonymize(second)
		if got := s.Restore(a); got != first {
			t.Errorf("Restore: %q became %q and then %q", first, a, got)
		}
		if got := s.RestoreResponse(a); got != first {
			t.Errorf("RestoreResponse: %q became %q and then %q", first, a, got)
		}
	})
}

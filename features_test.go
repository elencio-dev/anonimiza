package anonimiza

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNumbersAfterWords(t *testing.T) {
	for in, want := range map[string]string{
		"CPF 12345678900":                       "CPF [CPF_1]", // wrong digits
		"cpf nº: 123 456 789 00":                "cpf nº: [CPF_1]",
		"tel 1133334444":                        "tel [TELEFONE_1]",
		"celular: 987654321":                    "celular: [TELEFONE_1]",
		"telefone fixo 3333-4444":               "telefone fixo [TELEFONE_1]",
		"pedido 11987654321":                    "pedido 11987654321",
		"conf: 11987654321":                     "conf: [TELEFONE_1]",
		"Código de rastreio 11912345678":        "Código de rastreio 11912345678",
		"pedido do cliente, ligar 11987654321":  "pedido do cliente, ligar [TELEFONE_1]",
		"protocolo (11) 98765-4321":             "protocolo [TELEFONE_1]",
		"total de 12345678900 itens no estoque": "total de 12345678900 itens no estoque",
	} {
		if got, _ := Anonymize(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestWithPattern(t *testing.T) {
	enrollment := WithPattern("MATRICULA", regexp.MustCompile(`\bM-([0-9]{6})\b`))
	in := "aluno M-123456, CPF 529.982.247-25, e M-654321, com [MATRICULA_1] escrito"
	safe, s := Anonymize(in, enrollment)
	if want := "aluno M-[MATRICULA_2], CPF [CPF_1], e M-[MATRICULA_3], com [MATRICULA_1] escrito"; safe != want {
		t.Errorf("got %q, want %q", safe, want)
	}
	if back := s.RestoreResponse(safe); back != in {
		t.Errorf("restored as %q", back)
	}

	// Patterns come before the library's detection, and the first one wins.
	safe, _ = Anonymize("529.982.247-25", WithPattern("INTERNO", regexp.MustCompile(`529\.982`)), WithPattern("OUTRO", regexp.MustCompile(`982`)))
	if safe != "[INTERNO_1].247-25" {
		t.Error(safe)
	}
	safe, _ = Anonymize("M-123456", enrollment, Ignore("MATRICULA"))
	if safe != "M-123456" {
		t.Error(safe)
	}
	// An expression that matches nothing must not loop or issue markers.
	if safe, _ = Anonymize("abc", WithPattern("VAZIO", regexp.MustCompile(`x*`))); safe != "abc" {
		t.Error(safe)
	}
}

func TestInvalidPatternPanics(t *testing.T) {
	re := regexp.MustCompile("a")
	for name, f := range map[string]func(){
		"lower case": func() { WithPattern("abc", re) },
		"digit":      func() { WithPattern("A1", re) },
		"long":       func() { WithPattern("ABCDEFGHIJKLM", re) },
		"nil":        func() { WithPattern("ABC", nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: did not panic", name)
				}
			}()
			f()
		}()
	}
}

func TestRedact(t *testing.T) {
	for name, options := range map[string][]Option{
		"numbered": nil,
		"key":      {WithKey(testKey(t, testSecret))},
	} {
		options = append(options, WithContextDetection(), Redact(Card))
		safe, s := Anonymize("cartão 4111 1111 1111 1111 ou 5555-5555-5555-4444", options...)
		if safe != "cartão [CARTAO] ou [CARTAO]" {
			t.Errorf("%s: got %q", name, safe)
		}
		if s.RestoreResponse(safe) != safe || s.Counts()[Card] != 2 {
			t.Errorf("%s: %q, %v", name, s.RestoreResponse(safe), s.Counts())
		}
		if len(s.stored().byMarker) != 0 {
			t.Errorf("%s: value was stored", name)
		}
	}
}

func TestDetect(t *testing.T) {
	s := NewSession()
	got := s.Detect("CPF 529.982.247-25 e ana@x.com")
	want := []Finding{{CPF, 4, 18}, {Email, 21, 30}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if len(s.Counts()) != 0 {
		t.Error("Detect changed the session")
	}
}

func TestDiscardOverwritesValues(t *testing.T) {
	s := NewSession()
	safe := s.Anonymize("ana@x.com")
	v := s.stored()
	value := v.byMarker["[EMAIL_1]"]
	if string(value) != "ana@x.com" {
		t.Fatalf("%q", value)
	}
	s.Discard()
	if !bytes.Equal(value, make([]byte, len(value))) || !bytes.Equal(v.salt, make([]byte, len(v.salt))) {
		t.Error("memory was not overwritten")
	}
	if got := s.Restore(safe); got != safe {
		t.Errorf("restored %q after Discard", got)
	}
}

func TestKeyDerive(t *testing.T) {
	key := testKey(t, testSecret)
	in := "CPF 529.982.247-25"
	a, _ := Anonymize(in, WithKey(key.Derive("cliente-42")))
	// Computed with openssl. It is part of the contract, like the other pseudonyms.
	if a != "CPF [CPF_2AC66185E98BF105]" {
		t.Errorf("got %s", a)
	}
	b, _ := Anonymize(in, WithKey(key.Derive("cliente-43")))
	c, _ := Anonymize(in, WithKey(key))
	if a == b || a == c || b == c {
		t.Error("scopes share pseudonyms")
	}
	defer func() {
		if recover() == nil {
			t.Error("the empty key did not panic")
		}
	}()
	Key{}.Derive("x")
}

func TestStoreIsolatesSessions(t *testing.T) {
	st := NewStore(time.Hour)
	ana, bia := st.Session("ana"), st.Session("bia")
	marker := ana.Anonymize("ana@x.com")
	if got := bia.RestoreResponse(marker); got != marker {
		t.Errorf("one user got the data of another: %q", got)
	}
	if st.Session("ana").Restore(marker) != "ana@x.com" {
		t.Error("the session was not kept")
	}
	st.Forget("ana")
	if ana.Restore(marker) != marker || st.Session("ana") == ana {
		t.Error("the session was not forgotten")
	}
	st.Forget("nobody")
	st.ForgetAll()
	if st.Len() != 0 {
		t.Error(st.Len())
	}
}

func TestStoreDiscardsIdleSessions(t *testing.T) {
	const idle = 200 * time.Millisecond
	st := NewStore(idle)
	s := st.Session("a")
	marker := s.Anonymize("ana@x.com")
	for i := 0; i < 4; i++ { // in use for longer than the idle time
		time.Sleep(idle / 2)
		if st.Session("a") != s {
			t.Fatal("a session in use was discarded")
		}
	}
	for end := time.Now().Add(10 * time.Second); st.Len() > 0; time.Sleep(idle / 10) {
		if time.Now().After(end) {
			t.Fatal("the idle session was not discarded")
		}
	}
	if s.Restore(marker) != marker {
		t.Error("values were kept")
	}
}

func TestStoreConcurrentUse(t *testing.T) {
	st := NewStore(time.Millisecond)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				in := id + "@x.com"
				s := st.Session(id)
				// It may be discarded in the meantime, but never return other data.
				if got := s.Restore(s.Anonymize(in)); got != in && !strings.HasPrefix(got, "[EMAIL_") {
					t.Errorf("got %q", got)
				}
				if j%50 == 0 {
					st.Forget(id)
				}
			}
		}(fmt.Sprintf("user%d", i%4))
	}
	wg.Wait()
	st.ForgetAll()
}

func TestStoreRequiresIdleTime(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("did not panic")
		}
	}()
	NewStore(0)
}

func TestStream(t *testing.T) {
	s := NewSession()
	s.Anonymize("ana@x.com 529.982.247-25")
	st := s.Stream()
	var got []string
	for _, p := range []string{"Olá [EM", "AIL", "_1", "], seu CPF_", "1 e [link", "](x)"} {
		got = append(got, st.Write(p))
	}
	got = append(got, st.Flush())
	want := []string{"Olá ", "", "", "ana@x.com, seu ", "529.982.247-25 e ", "[link](x)", ""}
	if fmt.Sprintf("%q", got) != fmt.Sprintf("%q", want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestStreamJSONEscapesValues(t *testing.T) {
	s := NewSession(WithPattern("APELIDO", regexp.MustCompile(`".*"`)))
	s.Anonymize(`"Zé \ Bia"`)
	st := s.StreamJSON()
	got := st.Write(`{"nome":"[APELIDO`) + st.Write(`_1]"}`) + st.Flush()
	if want := `{"nome":"\"Zé \\ Bia\""}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// Whatever the pieces are, the result is the same as restoring the whole text.
func FuzzStream(f *testing.F) {
	for _, seed := range []string{
		"[EMAIL_1] e [CPF_1]", `\[EMAIL\_1\] CPF_1 xCPF_1 AB_CPF_1`, "[ cpf 1 ][CPF 1", "ABCDEFGHIJKLMCPF_1 [CPF_1", `C:\[EMAIL_1]`,
		"CPF_1CPF_1 CPF_1é_CPF_1", "[[CPF_1]] [CPF_12345678901234567]",
	} {
		f.Add(seed, uint8(1), uint8(3))
	}
	s := NewSession()
	s.Anonymize("ana@x.com 529.982.247-25")
	f.Fuzz(func(t *testing.T, text string, a, b uint8) {
		want := s.RestoreResponse(text)
		st := s.Stream()
		var got strings.Builder
		for i, rest := 0, text; ; i++ {
			n := 1 + int([]uint8{a, b}[i%2])%8
			if n > len(rest) {
				got.WriteString(st.Write(rest))
				break
			}
			got.WriteString(st.Write(rest[:n]))
			rest = rest[n:]
		}
		got.WriteString(st.Flush())
		if got.String() != want {
			t.Errorf("%q in pieces of %d and %d: got %q, want %q", text, a, b, got.String(), want)
		}
	})
}

func TestKindsHasEveryDetector(t *testing.T) {
	kinds := map[Kind]bool{}
	for _, k := range Kinds() {
		kinds[k] = true
		if !reKind.MatchString(string(k)) || !knownKinds[k] {
			t.Errorf("%s: invalid or never detected", k)
		}
	}
	if len(kinds) != len(knownKinds) {
		t.Errorf("Kinds has %d, detectors have %d", len(kinds), len(knownKinds))
	}
}

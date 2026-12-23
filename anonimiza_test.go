package anonimiza

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestAnonymize(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"masked cpf", "CPF 529.982.247-25.", "CPF [CPF_1]."},
		{"unmasked cpf", "cpf=52998224725", "cpf=[CPF_1]"},
		{"cpf next to letters", "cpf52998224725", "cpf[CPF_1]"},
		{"cpf in csv", "1,52998224725,ativo", "1,[CPF_1],ativo"},
		{"mistyped cpf", "529.982.247-26", "[CPF_1]"},
		{"eleven invalid digits", "pedido 52998224726", "pedido 52998224726"},
		{"cnpj", "11.222.333/0001-81", "[CNPJ_1]"},
		{"unmasked cnpj", "cnpj 11222333000181", "cnpj [CNPJ_1]"},
		{"alphanumeric cnpj", "12.ABC.345/01DE-35 e 12ABC34501DE35", "[CNPJ_1] e [CNPJ_2]"},
		{"email", "fale com joao.silva+nf@empresa.com.br.", "fale com [EMAIL_1]."},
		{"email with decomposed accent", "joa\u0303o@x.com", "[EMAIL_1]"},
		{"email with cpf", "52998224725@x.com", "[EMAIL_1]"},
		{"mobile", "(11) 98765-4321", "[TELEFONE_1]"},
		{"international mobile", "+55 11 98765-4321", "[TELEFONE_1]"},
		{"mobile in link", "https://wa.me/5511987654321", "https://wa.me/[TELEFONE_1]"},
		{"landline", "(21) 3333-4444", "[TELEFONE_1]"},
		{"no area code", "liga 98765-4321", "liga [TELEFONE_1]"},
		{"no-break hyphen and space", "(11)\u00a098765\u20114321", "[TELEFONE_1]"},
		{"random pix", "123e4567-e89b-42d3-a456-426614174000", "[PIX_1]"},
		{"timestamp", "ts=1734950000", "ts=1734950000"},
		{"decimal", "0.11987654321", "0.11987654321"},
		{"date and amount", "23/12/2026 R$ 1.234.567,89", "23/12/2026 R$ 1.234.567,89"},
		{"ip", "192.168.100.200", "192.168.100.200"},
		{"repeated", "a@b.com, c@d.com, a@b.com", "[EMAIL_1], [EMAIL_2], [EMAIL_1]"},
		{"empty", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, s := Anonymize(c.input)
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if back := s.Restore(got); back != c.input {
				t.Errorf("restore: got %q, want %q", back, c.input)
			}
		})
	}
}

func TestMarkerAlreadyInText(t *testing.T) {
	input := "literal [CPF_1] e 529.982.247-25"
	got, s := Anonymize(input)
	if got != "literal [CPF_1] e [CPF_2]" || s.Restore(got) != input {
		t.Errorf("marker collision: %q", got)
	}
	if n := s.Counts()[CPF]; n != 1 {
		t.Errorf("count = %d, want 1", n)
	}
}

// A kind whose marker reMarker does not recognize would never be restored.
func TestMarkerOfEveryKindIsRecognized(t *testing.T) {
	for _, d := range detectors {
		m := formatMarker(string(d.kind), "10")
		if reMarker.FindString(m) != m {
			t.Errorf("reMarker does not recognize %q", m)
		}
	}
}

func TestSessionKeepsMarkers(t *testing.T) {
	s := NewSession()
	s.Anonymize("a@b.com")
	if got := s.Anonymize("c@d.com e a@b.com"); got != "[EMAIL_2] e [EMAIL_1]" {
		t.Error(got)
	}
	if got := s.Restore("[EMAIL_1] [EMAIL_9]"); got != "a@b.com [EMAIL_9]" {
		t.Error(got)
	}
}

func TestIgnore(t *testing.T) {
	id := "123e4567-e89b-42d3-a456-426614174000"
	if got, _ := Anonymize(id, Ignore(Pix)); got != id {
		t.Error(got)
	}
}

func TestSessionDoesNotLeakInLogs(t *testing.T) {
	_, s := Anonymize("segredo@empresa.com")
	for _, f := range []string{"%v", "%+v", "%#v", "%s", "%d", "%q"} {
		if out := fmt.Sprintf(f, s); strings.Contains(out, "segredo") {
			t.Errorf("%s leaked: %s", f, out)
		}
	}
}

func TestConcurrentUse(t *testing.T) {
	s := NewSession()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := fmt.Sprintf("u%d@x.com", i)
			if got := s.Restore(s.Anonymize(in)); got != in {
				t.Errorf("got %q, want %q", got, in)
			}
		}(i)
	}
	wg.Wait()
}

func FuzzRoundTrip(f *testing.F) {
	f.Add("CPF 529.982.247-25, tel (11) 98765-4321, a@b.com [CPF_1]")
	f.Add("ç12.ABC.345/01DE-35\xff")
	f.Fuzz(func(t *testing.T, in string) {
		out, s := Anonymize(in)
		if back := s.Restore(out); back != in {
			t.Errorf("input %q, output %q, restored %q", in, out, back)
		}
	})
}

func BenchmarkAnonymize(b *testing.B) {
	in := strings.Repeat("Cliente 529.982.247-25 pediu contato em (11) 98765-4321 ou ana@x.com.br. ", 100)
	b.SetBytes(int64(len(in)))
	for i := 0; i < b.N; i++ {
		Anonymize(in)
	}
}

func ExampleAnonymize() {
	safe, sessao := Anonymize("Ana, CPF 529.982.247-25, ana@x.com.br")
	fmt.Println(safe)
	fmt.Println(sessao.Restore(safe))
	// Output:
	// Ana, CPF [CPF_1], [EMAIL_1]
	// Ana, CPF 529.982.247-25, ana@x.com.br
}

package anonimiza

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func testKey(t testing.TB, secret string) Key {
	t.Helper()
	c, err := NewKey([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Recorded pseudonyms must never change: see docs/adr/0004. The codes were computed
// with openssl:
//
//	printf 'CPF:52998224725' | openssl dgst -sha256 -hmac <secret>
func TestKnownPseudonyms(t *testing.T) {
	key := testKey(t, testSecret)
	for _, c := range []struct{ text, value, marker string }{
		{"CPF 529.982.247-25", "529.982.247-25", "[CPF_365A5FA9B655A3E9]"},
		{"12.abc.345/01de-35", "12.abc.345/01de-35", "[CNPJ_AB2AD3BD8387C265]"},
		{"Ana@X.com", "Ana@X.com", "[EMAIL_66DAD5658C7F4F72]"},
		{"+55 (11) 98765-4321", "+55 (11) 98765-4321", "[TELEFONE_8581D64A86C473C2]"},
		{"123E4567-E89B-42D3-A456-426614174000", "123E4567-E89B-42D3-A456-426614174000", "[PIX_7CDDDAD20ECA4A45]"},
		{"Cliente: ZULEICA  PRADO", "ZULEICA  PRADO", "[NOME_19B0E1A392E8EE27]"},
		{"Cliente: Niccolò Peña", "Niccolò Peña", "[NOME_22E8F636B72CADA5]"},
		{"mora em São Paulo", "São Paulo", "[CIDADE_B866EF79B0AF3905]"},
		{"Rua das Flores, 10", "Rua das Flores, 10", "[ENDERECO_29AB0BBF5E251F64]"},
		{"01310-100", "01310-100", "[CEP_ED44BE39CEEAAFF5]"},
		{"RG 12.345.678-x", "12.345.678-x", "[RG_83B01028A2EFA2C7]"},
		{"nascimento: 1/2/1990", "1/2/1990", "[NASCIMENTO_C6D755432E283380]"},
		{"nascimento: 1º de fevereiro de 1990", "1º de fevereiro de 1990", "[NASCIMENTO_C6D755432E283380]"},
		{"4111 1111 1111 1111", "4111 1111 1111 1111", "[CARTAO_49272E6C8081CE2C]"},
		{"PIS 120.56789.01-6", "120.56789.01-6", "[PIS_90F9F947B3C678F1]"},
		{"CNH 02650306461", "02650306461", "[CNH_5FCC25F77D53D67E]"},
		{"Título de eleitor 1234 5678 0140", "1234 5678 0140", "[TITULO_741479A247F4AC13]"},
		{"placa klm-4821", "klm-4821", "[PLACA_881AA8E996614616]"},
		{"conta 98765-4", "98765-4", "[CONTA_3603916138537AB2]"},
		{"passaporte fz123456", "fz123456", "[PASSAPORTE_1C15108ACEECF2C0]"},
	} {
		got, s := Anonymize(c.text, WithKey(key), WithContextDetection())
		if want := strings.Replace(c.text, c.value, c.marker, 1); got != want {
			t.Errorf("%q: got %q, want %q", c.text, got, want)
		}
		if back := s.Restore(got); back != c.text {
			t.Errorf("%q restored as %q", c.text, back)
		}
	}
}

// With a key, the marker comes from the value, so finding it again after Discard
// makes earlier markers restorable once more.
func TestDiscardWithKey(t *testing.T) {
	s := NewSession(WithKey(testKey(t, testSecret)))
	safe := s.Anonymize("ana@x.com")
	s.Discard()
	if got := s.Restore(safe); got != safe {
		t.Errorf("value still restorable after discard: %q", got)
	}
	s.Anonymize("ana@x.com")
	if got := s.Restore(safe); got != "ana@x.com" {
		t.Errorf("got %q", got)
	}
}

func FuzzPseudonyms(f *testing.F) {
	f.Add("Ana@X.com e ana@x.com, CPF 529.982.247-25")
	f.Add("nascimento: 1º de fevereiro de 1990, mora em Sa\u0303o Paulo")
	f.Fuzz(func(t *testing.T, in string) {
		key := testKey(t, testSecret)
		safe, s := Anonymize(in, WithKey(key), WithContextDetection())
		if again, _ := Anonymize(in, WithKey(key), WithContextDetection(), Irreversible()); again != safe {
			t.Errorf("%q became %q and %q", in, safe, again)
		}
		// What was restored has no markers left, except those written in the input.
		if back := s.Restore(safe); !strings.Contains(in, "_") && reMarker.MatchString(back) {
			t.Errorf("%q became %q and was restored as %q", in, safe, back)
		}
	})
}

func TestPseudonymIgnoresSpelling(t *testing.T) {
	c := testKey(t, testSecret)
	for _, spellings := range [][]string{
		{"529.982.247-25", "52998224725", "529 982 247 25"},
		{"12.ABC.345/01DE-35", "12abc34501de35"},
		{"Ana@X.com", "ana@x.com"},
		{"(11) 98765-4321", "+55 11 98765-4321", "011987654321"},
		{"123E4567-E89B-42D3-A456-426614174000", "123e4567-e89b-42d3-a456-426614174000"},
	} {
		want, _ := Anonymize(spellings[0], WithKey(c))
		for _, g := range spellings[1:] {
			if got, _ := Anonymize(g, WithKey(c)); got != want {
				t.Errorf("%q got %q, but %q got %q", spellings[0], want, g, got)
			}
		}
	}
}

func TestPseudonymSeparatesPeopleAndKeys(t *testing.T) {
	c := testKey(t, testSecret)
	ana, _ := Anonymize("ana@x.com", WithKey(c))
	bia, _ := Anonymize("bia@x.com", WithKey(c))
	other, _ := Anonymize("ana@x.com", WithKey(testKey(t, strings.Repeat("z", 32))))
	if ana == bia || ana == other {
		t.Errorf("equal pseudonyms: %q %q %q", ana, bia, other)
	}
}

func TestRestoreReturnsTheFirstSpelling(t *testing.T) {
	safe, s := Anonymize("529.982.247-25 e 52998224725", WithKey(testKey(t, testSecret)))
	if got := s.Restore(safe); got != "529.982.247-25 e 529.982.247-25" {
		t.Error(got)
	}
	if n := s.Counts()[CPF]; n != 1 {
		t.Errorf("count = %d, want 1", n)
	}
}

func TestIrreversibleDoesNotReturnOriginals(t *testing.T) {
	safe, s := Anonymize("ana@x.com, ana@x.com", WithKey(testKey(t, testSecret)), Irreversible())
	if got := s.Restore(safe); got != safe || strings.Contains(safe, "ana") {
		t.Errorf("text %q, restored %q", safe, got)
	}
	if n := s.Counts()[Email]; n != 1 {
		t.Errorf("count = %d, want 1", n)
	}
}

func TestIrreversibleRequiresKey(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Irreversible without WithKey should panic")
		}
	}()
	NewSession(Irreversible())
}

func TestShortOrEmptyKeyIsRejected(t *testing.T) {
	if _, err := NewKey([]byte(strings.Repeat("k", 31))); err == nil {
		t.Error("31-byte key was accepted")
	}
	defer func() {
		if recover() == nil {
			t.Error("empty Key should panic")
		}
	}()
	NewSession(WithKey(Key{}))
}

func TestKeyDoesNotChangeWithSourceBuffer(t *testing.T) {
	b := []byte(testSecret)
	c, _ := NewKey(b)
	before, _ := Anonymize("ana@x.com", WithKey(c))
	for i := range b {
		b[i] = 0
	}
	if after, _ := Anonymize("ana@x.com", WithKey(c)); after != before {
		t.Errorf("%q became %q", before, after)
	}
}

func TestKeyDoesNotLeakInLogs(t *testing.T) {
	c := testKey(t, testSecret)
	s := NewSession(WithKey(c))
	config := struct{ inner Key }{c}
	bytes := strings.Trim(fmt.Sprint([]byte(testSecret)[:8]), "[]")
	hex := fmt.Sprintf("%x", testSecret[:8])
	for _, v := range []any{c, &c, config, s} {
		outputs := []string{}
		for _, f := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d", "%q"} {
			outputs = append(outputs, fmt.Sprintf(f, v))
		}
		j, _ := json.Marshal(v)
		for _, out := range append(outputs, string(j)) {
			if strings.Contains(out, testSecret[:8]) || strings.Contains(out, bytes) || strings.Contains(out, hex) {
				t.Errorf("%T leaked: %s", v, out)
			}
		}
	}
}

func TestPseudonymsAlreadyWrittenAreKept(t *testing.T) {
	k := testKey(t, testSecret)
	sessions := []*Session{NewSession(WithContextDetection()), NewSession(WithContextDetection(), WithKey(k))}
	digits, tested := regexp.MustCompile(`\d{7}`), 0
	for i := 0; i < 20_000; i++ {
		m := k.pseudonym(Email, fmt.Sprintf("p%d@exemplo.com.br", i))
		code := m[len("[EMAIL_") : len(m)-1]
		// Only long sequences of digits could seem to be data. A code with nothing else
		// could be a card, so it is not trusted.
		if !digits.MatchString(code) || !strings.ContainsAny(code, "ABCDEF") {
			continue
		}
		tested++
		for _, s := range sessions {
			if got := s.Anonymize(m); got != m {
				t.Fatalf("%s became %s", m, got)
			}
		}
	}
	if tested < 100 {
		t.Errorf("only %d codes tested", tested)
	}
	const kept = "[EMAIL_CE84C43933322162]"
	for in, want := range map[string]string{
		kept + " 529.982.247-25 " + kept: kept + " [CPF_1] " + kept,
		"[CARTAO_4111111111111111]":      "[CARTAO_[CARTAO_1]]",
		"[529.982.247-25]":               "[[CPF_1]]",
		// Brackets are not enough to hide data.
		"[CPF_52998224725]":           "[CPF_[CPF_1]]",
		"[QUALQUER_11987654321ABCDE]": "[QUALQUER_[TELEFONE_1]ABCDE]",
		"[QUALQUER_A52998224725BCDE]": "[QUALQUER_A[CPF_1]BCDE]",
		"[cpf_A52998224725BCDE]":      "[cpf_A[CPF_1]BCDE]",
		"[CPF_A52998224725BCDEF]":     "[CPF_A[CPF_1]BCDEF]",
	} {
		if got, _ := Anonymize(in, WithContextDetection()); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestPseudonymsOfPatternsAlreadyWrittenAreKept(t *testing.T) {
	const text = "[PEDIDO_A52998224725BCDE]"
	withPattern := NewSession(WithPattern("PEDIDO", regexp.MustCompile(`P-\d+`)))
	if got := withPattern.Anonymize(text); got != text {
		t.Errorf("got %q", got)
	}
}

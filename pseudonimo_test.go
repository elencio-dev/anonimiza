package anonimiza

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const segredoDeTeste = "0123456789abcdef0123456789abcdef"

func chaveDeTeste(t testing.TB, segredo string) Chave {
	t.Helper()
	c, err := NovaChave([]byte(segredo))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// O valor esperado foi calculado com o openssl:
// printf 'CPF:52998224725' | openssl dgst -sha256 -hmac <segredo>
func TestPseudonimoConhecido(t *testing.T) {
	got, s := Anonimizar("CPF 529.982.247-25", ComChave(chaveDeTeste(t, segredoDeTeste)))
	if want := "CPF [CPF_365A5FA9B655A3E9]"; got != want {
		t.Errorf("obteve %q, queria %q", got, want)
	}
	if volta := s.Reverter(got); volta != "CPF 529.982.247-25" {
		t.Errorf("reversão: %q", volta)
	}
}

func TestPseudonimoIgnoraAGrafia(t *testing.T) {
	c := chaveDeTeste(t, segredoDeTeste)
	for _, grafias := range [][]string{
		{"529.982.247-25", "52998224725", "529 982 247 25"},
		{"12.ABC.345/01DE-35", "12abc34501de35"},
		{"Ana@X.com", "ana@x.com"},
		{"(11) 98765-4321", "+55 11 98765-4321", "011987654321"},
		{"123E4567-E89B-42D3-A456-426614174000", "123e4567-e89b-42d3-a456-426614174000"},
	} {
		quer, _ := Anonimizar(grafias[0], ComChave(c))
		for _, g := range grafias[1:] {
			if got, _ := Anonimizar(g, ComChave(c)); got != quer {
				t.Errorf("%q recebeu %q, mas %q recebeu %q", grafias[0], quer, g, got)
			}
		}
	}
}

func TestPseudonimoSeparaPessoasEChaves(t *testing.T) {
	c := chaveDeTeste(t, segredoDeTeste)
	ana, _ := Anonimizar("ana@x.com", ComChave(c))
	bia, _ := Anonimizar("bia@x.com", ComChave(c))
	outra, _ := Anonimizar("ana@x.com", ComChave(chaveDeTeste(t, strings.Repeat("z", 32))))
	if ana == bia || ana == outra {
		t.Errorf("pseudônimos iguais: %q %q %q", ana, bia, outra)
	}
}

func TestReverterDevolveAPrimeiraGrafia(t *testing.T) {
	seguro, s := Anonimizar("529.982.247-25 e 52998224725", ComChave(chaveDeTeste(t, segredoDeTeste)))
	if got := s.Reverter(seguro); got != "529.982.247-25 e 529.982.247-25" {
		t.Error(got)
	}
	if n := s.Contagem()[CPF]; n != 1 {
		t.Errorf("contagem = %d, queria 1", n)
	}
}

func TestSemReversaoNaoDevolveOriginais(t *testing.T) {
	seguro, s := Anonimizar("ana@x.com, ana@x.com", ComChave(chaveDeTeste(t, segredoDeTeste)), SemReversao())
	if got := s.Reverter(seguro); got != seguro || strings.Contains(seguro, "ana") {
		t.Errorf("texto %q, revertido %q", seguro, got)
	}
	if n := s.Contagem()[Email]; n != 1 {
		t.Errorf("contagem = %d, queria 1", n)
	}
}

func TestSemReversaoExigeChave(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("SemReversao sem ComChave deveria causar pânico")
		}
	}()
	NovaSessao(SemReversao())
}

func TestChaveCurtaOuVaziaERecusada(t *testing.T) {
	if _, err := NovaChave([]byte(strings.Repeat("k", 31))); err == nil {
		t.Error("chave de 31 bytes foi aceita")
	}
	defer func() {
		if recover() == nil {
			t.Error("Chave sem valor deveria causar pânico")
		}
	}()
	NovaSessao(ComChave(Chave{}))
}

func TestChaveNaoMudaComOBufferDeOrigem(t *testing.T) {
	b := []byte(segredoDeTeste)
	c, _ := NovaChave(b)
	antes, _ := Anonimizar("ana@x.com", ComChave(c))
	for i := range b {
		b[i] = 0
	}
	if depois, _ := Anonimizar("ana@x.com", ComChave(c)); depois != antes {
		t.Errorf("%q virou %q", antes, depois)
	}
}

func TestChaveNaoVazaEmLogs(t *testing.T) {
	c := chaveDeTeste(t, segredoDeTeste)
	s := NovaSessao(ComChave(c))
	config := struct{ interna Chave }{c}
	bytes := strings.Trim(fmt.Sprint([]byte(segredoDeTeste)[:8]), "[]")
	hexa := fmt.Sprintf("%x", segredoDeTeste[:8])
	for _, v := range []any{c, &c, config, s} {
		saidas := []string{}
		for _, f := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d", "%q"} {
			saidas = append(saidas, fmt.Sprintf(f, v))
		}
		j, _ := json.Marshal(v)
		for _, out := range append(saidas, string(j)) {
			if strings.Contains(out, segredoDeTeste[:8]) || strings.Contains(out, bytes) || strings.Contains(out, hexa) {
				t.Errorf("%T vazou: %s", v, out)
			}
		}
	}
}

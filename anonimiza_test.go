package anonimiza

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestAnonimizar(t *testing.T) {
	casos := []struct{ nome, entrada, quer string }{
		{"cpf com máscara", "CPF 529.982.247-25.", "CPF [CPF_1]."},
		{"cpf sem máscara", "cpf=52998224725", "cpf=[CPF_1]"},
		{"cpf colado em letras", "cpf52998224725", "cpf[CPF_1]"},
		{"cpf em csv", "1,52998224725,ativo", "1,[CPF_1],ativo"},
		{"cpf digitado errado", "529.982.247-26", "[CPF_1]"},
		{"onze dígitos inválidos", "pedido 52998224726", "pedido 52998224726"},
		{"cnpj", "11.222.333/0001-81", "[CNPJ_1]"},
		{"cnpj sem máscara", "cnpj 11222333000181", "cnpj [CNPJ_1]"},
		{"cnpj alfanumérico", "12.ABC.345/01DE-35 e 12ABC34501DE35", "[CNPJ_1] e [CNPJ_2]"},
		{"email", "fale com joao.silva+nf@empresa.com.br.", "fale com [EMAIL_1]."},
		{"email com cpf", "52998224725@x.com", "[EMAIL_1]"},
		{"celular", "(11) 98765-4321", "[TELEFONE_1]"},
		{"celular internacional", "+55 11 98765-4321", "[TELEFONE_1]"},
		{"celular em link", "https://wa.me/5511987654321", "https://wa.me/[TELEFONE_1]"},
		{"fixo", "(21) 3333-4444", "[TELEFONE_1]"},
		{"sem ddd", "liga 98765-4321", "liga [TELEFONE_1]"},
		{"hífen e espaço rígidos", "(11)\u00a098765\u20114321", "[TELEFONE_1]"},
		{"pix aleatória", "123e4567-e89b-42d3-a456-426614174000", "[PIX_1]"},
		{"timestamp", "ts=1734950000", "ts=1734950000"},
		{"decimal", "0.11987654321", "0.11987654321"},
		{"data e valor", "23/12/2026 R$ 1.234.567,89", "23/12/2026 R$ 1.234.567,89"},
		{"ip", "192.168.100.200", "192.168.100.200"},
		{"repetido", "a@b.com, c@d.com, a@b.com", "[EMAIL_1], [EMAIL_2], [EMAIL_1]"},
		{"vazio", "", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, s := Anonimizar(c.entrada)
			if got != c.quer {
				t.Errorf("obteve %q, queria %q", got, c.quer)
			}
			if volta := s.Reverter(got); volta != c.entrada {
				t.Errorf("reversão: obteve %q, queria %q", volta, c.entrada)
			}
		})
	}
}

func TestMarcadorJaExistente(t *testing.T) {
	entrada := "literal [CPF_1] e 529.982.247-25"
	got, s := Anonimizar(entrada)
	if got != "literal [CPF_1] e [CPF_2]" || s.Reverter(got) != entrada {
		t.Errorf("colisão de marcador: %q", got)
	}
	if n := s.Contagem()[CPF]; n != 1 {
		t.Errorf("contagem = %d, queria 1", n)
	}
}

// Um tipo cujo marcador reMarcador não reconhece nunca seria revertido.
func TestMarcadorDeTodoTipoEReconhecido(t *testing.T) {
	for _, d := range detectores {
		m := fmt.Sprintf(formatoMarcador, d.tipo, 10)
		if reMarcador.FindString(m) != m {
			t.Errorf("reMarcador não reconhece %q", m)
		}
	}
}

func TestSessaoMantemMarcadores(t *testing.T) {
	s := NovaSessao()
	s.Anonimizar("a@b.com")
	if got := s.Anonimizar("c@d.com e a@b.com"); got != "[EMAIL_2] e [EMAIL_1]" {
		t.Error(got)
	}
	if got := s.Reverter("[EMAIL_1] [EMAIL_9]"); got != "a@b.com [EMAIL_9]" {
		t.Error(got)
	}
}

func TestIgnorar(t *testing.T) {
	id := "123e4567-e89b-42d3-a456-426614174000"
	if got, _ := Anonimizar(id, Ignorar(Pix)); got != id {
		t.Error(got)
	}
}

func TestSessaoNaoVazaEmLogs(t *testing.T) {
	_, s := Anonimizar("segredo@empresa.com")
	for _, f := range []string{"%v", "%+v", "%#v", "%s", "%d", "%q"} {
		if out := fmt.Sprintf(f, s); strings.Contains(out, "segredo") {
			t.Errorf("%s vazou: %s", f, out)
		}
	}
}

func TestUsoConcorrente(t *testing.T) {
	s := NovaSessao()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := fmt.Sprintf("u%d@x.com", i)
			if got := s.Reverter(s.Anonimizar(in)); got != in {
				t.Errorf("obteve %q, queria %q", got, in)
			}
		}(i)
	}
	wg.Wait()
}

func FuzzIdaEVolta(f *testing.F) {
	f.Add("CPF 529.982.247-25, tel (11) 98765-4321, a@b.com [CPF_1]")
	f.Add("ç12.ABC.345/01DE-35\xff")
	f.Fuzz(func(t *testing.T, in string) {
		out, s := Anonimizar(in)
		if volta := s.Reverter(out); volta != in {
			t.Errorf("entrada %q, saída %q, volta %q", in, out, volta)
		}
	})
}

func BenchmarkAnonimizar(b *testing.B) {
	in := strings.Repeat("Cliente 529.982.247-25 pediu contato em (11) 98765-4321 ou ana@x.com.br. ", 100)
	b.SetBytes(int64(len(in)))
	for i := 0; i < b.N; i++ {
		Anonimizar(in)
	}
}

func ExampleAnonimizar() {
	seguro, sessao := Anonimizar("Ana, CPF 529.982.247-25, ana@x.com.br")
	fmt.Println(seguro)
	fmt.Println(sessao.Reverter(seguro))
	// Output:
	// Ana, CPF [CPF_1], [EMAIL_1]
	// Ana, CPF 529.982.247-25, ana@x.com.br
}

package anonimiza

import (
	"strings"
	"testing"
	"time"
)

func TestComContexto(t *testing.T) {
	casos := []struct{ nome, entrada, quer string }{
		{"exemplo da proposta", "O cliente João da Silva reside em Campinas.", "O cliente [NOME_1] reside em [CIDADE_1]."},
		{"rótulo", "Nome: Ana, CPF 529.982.247-25", "Nome: [NOME_1], CPF [CPF_1]"},
		{"rótulo seguinte na mesma linha", "NOME: JOÃO DOS SANTOS CPF: 529.982.247-25", "NOME: [NOME_1] CPF: [CPF_1]"},
		{"json", `{"nome":"Zuleica Prado","cidade":"São Luís"}`, `{"nome":"[NOME_1]","cidade":"[CIDADE_1]"}`},
		{"tratamento", "A Dra. Iolanda D'Ávila atendeu o Sr. Kim.", "A Dra. [NOME_1] atendeu o Sr. [NOME_2]."},
		{"apresentação", "Oi, meu nome é Tainá e moro em Ouro Preto/MG", "Oi, meu nome é [NOME_1] e moro em [CIDADE_1]/MG"},
		{"prenome comum com sobrenome", "Ontem Maria Souza ligou", "Ontem [NOME_1] ligou"},
		{"endereço", "Entregar na Rua das Flores, 123, apto 45B, amanhã", "Entregar na [ENDERECO_1], amanhã"},
		{"endereço abreviado", "Av. Paulista 1578 - Bela Vista", "[ENDERECO_1] - Bela Vista"},
		{"endereço com data", "rua 15 de Novembro, nº 10", "[ENDERECO_1]"},
		{"endereço e cep", "Rua Augusta CEP 01310-100", "[ENDERECO_1] [CEP_1]"},
		{"cep sem hífen", "cep: 01310100", "cep: [CEP_1]"},
		{"rg", "RG nº 12.345.678-X SSP/SP", "RG nº [RG_1] SSP/SP"},
		{"nascimento", "Data de nascimento: 01/02/1990", "Data de nascimento: [NASCIMENTO_1]"},
		{"nascimento por extenso", "nascida em 1º de março de 1985", "nascida em [NASCIMENTO_1]"},
		{"cartão", "cartão 4111 1111 1111 1111", "cartão [CARTAO_1]"},
		{"cartão parecido com telefone", "5521 3333 4444 5550", "[CARTAO_1]"},

		{"cartão com dígito errado", "4111 1111 1111 1112", "4111 1111 1111 1112"},
		{"data comum", "reunião em 01/02/2026", "reunião em 01/02/2026"},
		{"cliente sem nome", "O cliente Final e o cliente pediram", "O cliente Final e o cliente pediram"},
		{"gatilho dentro de outra palavra", "sobrenome Teste, charrua Azul", "sobrenome Teste, charrua Azul"},
		{"oito dígitos sem cep", "protocolo 01310100", "protocolo 01310100"},
		{"prenome sozinho", "Rosa é uma cor", "Rosa é uma cor"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, s := Anonimizar(c.entrada, ComContexto())
			if got != c.quer {
				t.Errorf("obteve %q, queria %q", got, c.quer)
			}
			if volta := s.Reverter(got); volta != c.entrada {
				t.Errorf("reversão: obteve %q, queria %q", volta, c.entrada)
			}
		})
	}
}

func TestSemContextoNadaMuda(t *testing.T) {
	in := "O cliente João da Silva, RG 12.345.678-9, reside na Rua Augusta, 10, CEP 01310-100"
	if got, _ := Anonimizar(in); got != in {
		t.Error(got)
	}
}

func TestIgnorarValeEmQualquerOrdem(t *testing.T) {
	in := "cliente Ana mora em Recife"
	for _, o := range [][]Opcao{{ComContexto(), Ignorar(Nome)}, {Ignorar(Nome), ComContexto()}} {
		if got, _ := Anonimizar(in, o...); got != "cliente Ana mora em [CIDADE_1]" {
			t.Error(got)
		}
	}
}

func TestPseudonimoDeNomeIgnoraAGrafia(t *testing.T) {
	c := chaveDeTeste(t, segredoDeTeste)
	a, _ := Anonimizar("cliente João da Silva", ComContexto(), ComChave(c))
	b, _ := Anonimizar("cliente JOÃO  DA SILVA", ComContexto(), ComChave(c))
	if a != b || !strings.HasPrefix(a, "cliente [NOME_") {
		t.Errorf("%q e %q", a, b)
	}
}

// Textos vêm de fora: entradas repetitivas não podem travar a aplicação. Com 8
// vezes mais texto, uma busca linear leva cerca de 8 vezes mais tempo, e uma
// quadrática, 64.
func TestContextoComEntradaHostil(t *testing.T) {
	medir := func(parte string, tamanho int) time.Duration {
		in := strings.Repeat(parte, tamanho/len(parte))
		menor := time.Hour
		for i := 0; i < 2; i++ {
			inicio := time.Now()
			Anonimizar(in, ComContexto())
			if d := time.Since(inicio); d < menor {
				menor = d
			}
		}
		return menor
	}
	for _, parte := range []string{"A", "Maria CPF ", "nome ", "cliente CPF ", "Rua ", "4111 ", "nome: ", "Maria"} {
		if curto, longo := medir(parte, 1_000), medir(parte, 8_000); longo > 30*curto {
			t.Errorf("%q: %v com 1 KB e %v com 8 KB", parte, curto, longo)
		}
	}
}

func FuzzIdaEVoltaComContexto(f *testing.F) {
	f.Add("cliente João da Silva, Rua das Flores, 12, mora em Campinas, nascido em 01/02/1990")
	f.Add("ção nome: Ana\xff CEP 01310-100")
	f.Fuzz(func(t *testing.T, in string) {
		out, s := Anonimizar(in, ComContexto())
		if volta := s.Reverter(out); volta != in {
			t.Errorf("entrada %q, saída %q, volta %q", in, out, volta)
		}
	})
}

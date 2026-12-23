package anonimiza

import (
	"strings"
	"testing"
	"time"
)

func TestWithContextDetection(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"name and city", "O cliente João da Silva reside em Campinas.", "O cliente [NOME_1] reside em [CIDADE_1]."},
		{"label", "Nome: Ana, CPF 529.982.247-25", "Nome: [NOME_1], CPF [CPF_1]"},
		{"next label on the same line", "NOME: JOÃO DOS SANTOS CPF: 529.982.247-25", "NOME: [NOME_1] CPF: [CPF_1]"},
		{"json", `{"nome":"Zuleica Prado","cidade":"São Luís"}`, `{"nome":"[NOME_1]","cidade":"[CIDADE_1]"}`},
		{"title", "A Dra. Iolanda D'Ávila atendeu o Sr. Kim.", "A Dra. [NOME_1] atendeu o Sr. [NOME_2]."},
		{"introduction", "Oi, meu nome é Tainá e moro em Ouro Preto/MG", "Oi, meu nome é [NOME_1] e moro em [CIDADE_1]/MG"},
		{"common first name with surname", "Ontem Maria Souza ligou", "Ontem [NOME_1] ligou"},
		{"address", "Entregar na Rua das Flores, 123, apto 45B, amanhã", "Entregar na [ENDERECO_1], amanhã"},
		{"abbreviated address", "Av. Paulista 1578 - Bela Vista", "[ENDERECO_1] - Bela Vista"},
		{"address with date", "rua 15 de Novembro, nº 10", "[ENDERECO_1]"},
		{"address and cep", "Rua Augusta CEP 01310-100", "[ENDERECO_1] [CEP_1]"},
		{"cep without hyphen", "cep: 01310100", "cep: [CEP_1]"},
		{"rg", "RG nº 12.345.678-X SSP/SP", "RG nº [RG_1] SSP/SP"},
		{"birth date", "Data de nascimento: 01/02/1990", "Data de nascimento: [NASCIMENTO_1]"},
		{"spelled out birth date", "nascida em 1º de março de 1985", "nascida em [NASCIMENTO_1]"},
		{"card", "cartão 4111 1111 1111 1111", "cartão [CARTAO_1]"},
		{"card that looks like a phone", "5521 3333 4444 5550", "[CARTAO_1]"},
		{"card with dots", "4111.1111.1111.1111", "[CARTAO_1]"},
		{"surname with d'", "cliente João d'Ávila saiu", "cliente [NOME_1] saiu"},
		{"foreign surname", "cliente Carlos de la Cruz saiu", "cliente [NOME_1] saiu"},
		{"surname Novo", "cliente Ana Novo da Silva saiu", "cliente [NOME_1] saiu"},
		{"decomposed accents", "cliente Joa\u0303o da Silva saiu", "cliente [NOME_1] saiu"},
		{"number with dot", "Rua das Flores, 1.234, fundos", "[ENDERECO_1], fundos"},
		{"number with letter", "Rua das Flores, 123A, fundos", "[ENDERECO_1], fundos"},

		{"name in lower case", "falei com maria das graças oliveira ontem", "falei com [NOME_1] ontem"},
		{"first name after a preposition", "Falei com a Juliana ontem", "Falei com a [NOME_1] ontem"},
		{"conditional sentence", "Caso Maria Souza ligue, avise", "Caso [NOME_1] ligue, avise"},
		{"ambiguous first name with an unknown surname", "Francisco Tanaka e Marina Kowalski ligaram", "[NOME_1] e [NOME_2] ligaram"},
		{"label above the value", "Paciente\nKim Tanaka\n\nMédica:\n  Lia Kern", "Paciente\n[NOME_1]\n\nMédica:\n  [NOME_2]"},
		{"name with a numeral", "José Carlos Oliveira II assinou", "[NOME_1] assinou"},
		{"blood pressure", "Paciente Antônia Lemos, PA 130x80", "Paciente [NOME_1], PA 130x80"},
		{"state of Pará", "Entrega em Belém, PA", "Entrega em [CIDADE_1], PA"},
		{"bank account with a dot", "ag. 1234-5 c/c 12.345-6", "ag. [CONTA_1] c/c [CONTA_2]"},
		{"month and law", "Domingos Festivos e Marco Civil", "Domingos Festivos e Marco Civil"},
		{"signature", "Abs,\nTiago", "Abs,\n[NOME_1]"},
		{"first name alone", "Quem me atendeu foi a Zuleica.", "Quem me atendeu foi a [NOME_1]."},
		{"first name alone at the start", "Renata confirmou. Ontem Jandira faltou", "[NOME_1] confirmou. Ontem [NOME_2] faltou"},
		{"first names in a list", "Participantes: Caio, Edvaldo e Priscila", "Participantes: [NOME_1], [NOME_2] e [NOME_3]"},
		{"first name before a label", "Renata CPF 529.982.247-25", "[NOME_1] CPF [CPF_1]"},
		{"nickname", "Pergunta pro Beto se a Duda vem", "Pergunta pro [NOME_1] se a [NOME_2] vem"},
		{"relative", "Veio com a esposa, Ayodele, e o filho Jorel", "Veio com a esposa, [NOME_1], e o filho [NOME_2]"},
		{"greeting", "Oi, Ayodele! Tudo bem?", "Oi, [NOME_1]! Tudo bem?"},
		{"greeting on its own line", "Bom dia, Jorel\nSegue o contrato", "Bom dia, [NOME_1]\nSegue o contrato"},
		{"ambiguous first name with a person's context", "Falei com a Marina. Oi, Clara, tudo certo", "Falei com a [NOME_1]. Oi, [NOME_2], tudo certo"},
		{"initial that is also a word", "Dr. Paulo A. Souza e Cliente João O. Silva", "Dr. [NOME_1] e Cliente [NOME_2]"},
		{"city with a word that is not a name", "Moro em Morro da Fumaça", "Moro em [CIDADE_1]"},
		{"job without accent", "Nome: Tecnico", "Nome: Tecnico"},
		{"job after the name", "Cliente João Silva Gerente", "Cliente [NOME_1] Gerente"},
		{"label without accent", "Nome: Kiyomi Zanetti PROFISSAO Pintora", "Nome: [NOME_1] PROFISSAO Pintora"},
		{"nicknames", "O Tião falou com o Zé e a Aninha", "O [NOME_1] falou com o [NOME_2] e a [NOME_3]"},
		{"sentence in capital letters", "CARLOS PAGOU O BOLETO", "[NOME_1] PAGOU O BOLETO"},
		{"client in capital letters", "CLIENTE JOÃO KOWALSKI NÃO PAGOU. CLIENTE PEDIU PRAZO", "CLIENTE [NOME_1] NÃO PAGOU. CLIENTE PEDIU PRAZO"},
		{"title case", "Juliana Vai Hoje", "[NOME_1] Vai Hoje"},
		{"family in lower case", "a tia cida e meu primo jonas vem", "a tia [NOME_1] e meu primo [NOME_2] vem"},
		{"family and friends", "minha tia Ayodele e meu amigo Jorel", "minha tia [NOME_1] e meu amigo [NOME_2]"},
		{"introduction with an unknown name", "Bom dia, aqui é a Ayodele Okada do 302", "Bom dia, aqui é a [NOME_1] do 302"},
		{"greeting without a comma", "Oi Ayodele, tudo bem? Parabéns Jorel!", "Oi [NOME_1], tudo bem? Parabéns [NOME_2]!"},
		{"lower case and a verb", "juliana me ligou e o tonho caiu", "[NOME_1] me ligou e o [NOME_2] caiu"},
		{"repeated name", "Oi, Ayodele! A Ayodele ligou. Ayodele Okada pagou", "Oi, [NOME_1]! A [NOME_1] ligou. [NOME_2] pagou"},
		{"repeated name before the clue", "Jorel saiu. Cliente: Jorel", "[NOME_1] saiu. Cliente: [NOME_1]"},
		{"repeated ambiguous name", "Falei com a Rosa. Depois a Rosa saiu. Rosa é uma cor", "Falei com a [NOME_1]. Depois a [NOME_1] saiu. Rosa é uma cor"},
		{"repeated name after a label", "Nome: Ayodele Okada\nAyodele pediu prazo", "Nome: [NOME_1]\n[NOME_2] pediu prazo"},
		{"abbreviated middle name", "esposa: Rosângela M. Tavares", "esposa: [NOME_1]"},
		{"two people", "Renan Couto e Débora Lins assinaram", "[NOME_1] e [NOME_2] assinaram"},
		{"surname with e", "Joana de Souza e Silva assinou", "[NOME_1] assinou"},
		{"unknown first name", "Thaynara Vasconcelos assinou", "[NOME_1] assinou"},
		{"address in lower case", "entregar na rua sete de setembro, 45", "entregar na [ENDERECO_1]"},
		{"city after an address", "Rua Tupi, 90, Curitiba", "[ENDERECO_1], [CIDADE_1]"},
		{"city and state", "Entrega em Olinda/PE", "Entrega em [CIDADE_1]/PE"},
		{"pis before cpf", "PIS 529.98224.72-5", "PIS [PIS_1]"},
		{"driver's license", "CNH nº 02650306461", "CNH nº [CNH_1]"},
		{"voter id", "título de eleitor: 1234 5678 0140", "título de eleitor: [TITULO_1]"},
		{"plates", "placa ABC1D23 e placa: KLM-4821", "placa [PLACA_1] e placa: [PLACA_2]"},
		{"plate of a vehicle", "Placa do carro: ABC1D23. A placa da moto do cliente é KLM-4821", "Placa do carro: [PLACA_1]. A placa da moto do cliente é [PLACA_2]"},
		{"plate that is not of a vehicle", "placa de som USB2023", "placa de som USB2023"},
		{"bank account", "agência 1234-5, conta 98765-4", "agência [CONTA_1], conta [CONTA_2]"},
		{"passport", "passaporte nº FZ123456", "passaporte nº [PASSAPORTE_1]"},

		{"lower case word that is also a name", "alterações feitas por tais programas", "alterações feitas por tais programas"},
		{"places", "São Mateus, Dom Pedro II e Colégio José Bonifácio", "São Mateus, Dom Pedro II e Colégio José Bonifácio"},
		{"king", "coroação do Rei Eduardo VII", "coroação do Rei Eduardo VII"},
		{"next sentence", "proteção ao trabalhador. Movimento sindical", "proteção ao trabalhador. Movimento sindical"},
		{"next line", "consentimento do titular\nInformação clara", "consentimento do titular\nInformação clara"},
		{"highway", "Rodovia BR-116, km 32", "Rodovia BR-116, km 32"},
		{"acronym", "órgão SSP/SP", "órgão SSP/SP"},
		{"street without number in lower case", "rua sem saída, cuidado", "rua sem saída, cuidado"},
		{"card with wrong digit", "4111 1111 1111 1112", "4111 1111 1111 1112"},
		{"ordinary date", "reunião em 01/02/2026", "reunião em 01/02/2026"},
		{"client without name", "O cliente Final e o cliente pediram", "O cliente Final e o cliente pediram"},
		{"trigger inside another word", "sobrenome Teste, charrua Azul", "sobrenome Teste, charrua Azul"},
		{"eight digits without cep", "protocolo 01310100", "protocolo 01310100"},
		{"introduction and greeting without a name", "aqui é a Vivo. Aqui é o Suporte. sou o Gerente. Oi Nubank, tudo bem? Bom dia Brasil!", "aqui é a Vivo. Aqui é o Suporte. sou o Gerente. Oi Nubank, tudo bem? Bom dia Brasil!"},
		{"shops and schools", "Zé Delivery, Mari Lanches e colégio Pedro Álvares Cabral", "Zé Delivery, Mari Lanches e colégio Pedro Álvares Cabral"},
		{"name of a thing is not repeated", "A linguagem de nome Python cresceu. O Python é livre", "A linguagem de nome [NOME_1] cresceu. O Python é livre"},
		{"capital letter after a relation", "falei com a minha amiga Do trabalho", "falei com a minha amiga Do trabalho"},
		{"word that is not repeated as a name", "Nubank ligou e a Ayodele ligou", "Nubank ligou e a Ayodele ligou"},
		{"flower", "Rosa é uma cor", "Rosa é uma cor"},
		{"words that are also names", "Clara evidência em Israel. Vitória do time em Aparecida", "Clara evidência em Israel. Vitória do time em Aparecida"},
		{"first name in lower case", "a planta zuleica cresce", "a planta zuleica cresce"},
		{"greeting without a name", "Oi, Pessoal! Bom dia, Equipe! Olá, Tudo bem?", "Oi, Pessoal! Bom dia, Equipe! Olá, Tudo bem?"},
		{"saints and places", "Santa Helena, São Caetano, Colégio Renata, bairro Renata. Linha Porto Alegre-São Paulo", "Santa Helena, São Caetano, Colégio Renata, bairro Renata. Linha Porto Alegre-São Paulo"},
		{"relative without a name", "Minha filha não come. Mãe de dois", "Minha filha não come. Mãe de dois"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, s := Anonymize(c.input, WithContextDetection())
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if back := s.Restore(got); back != c.input {
				t.Errorf("restore: got %q, want %q", back, c.input)
			}
		})
	}
}

func TestNothingChangesWithoutContext(t *testing.T) {
	in := "O cliente João da Silva, RG 12.345.678-9, reside na Rua Augusta, 10, CEP 01310-100"
	if got, _ := Anonymize(in); got != in {
		t.Error(got)
	}
}

func TestIgnoreWorksInAnyOrder(t *testing.T) {
	in := "cliente Ana mora em Recife"
	for _, o := range [][]Option{{WithContextDetection(), Ignore(Name)}, {Ignore(Name), WithContextDetection()}} {
		if got, _ := Anonymize(in, o...); got != "cliente Ana mora em [CIDADE_1]" {
			t.Error(got)
		}
	}
}

func TestContextPseudonymIgnoresSpelling(t *testing.T) {
	c := testKey(t, testSecret)
	a, _ := Anonymize("cliente João da Silva", WithContextDetection(), WithKey(c))
	b, _ := Anonymize("cliente JOÃO  DA SILVA", WithContextDetection(), WithKey(c))
	if a != b || !strings.HasPrefix(a, "cliente [NOME_") {
		t.Errorf("%q e %q", a, b)
	}
	for _, spellings := range [][]string{
		{"cliente João D'Ávila", "cliente JOAO D’AVILA", "cliente Joa\u0303o D'Ávila"},
		{"DN: 01/02/1990", "DN: 1990-02-01", "DN: 1/2/1990", "DN: 1º de fevereiro de 1990", "DN: 01.02.1990"},
	} {
		want, _ := Anonymize(spellings[0], WithContextDetection(), WithKey(c))
		for _, g := range spellings[1:] {
			if got, _ := Anonymize(g, WithContextDetection(), WithKey(c)); got != want {
				t.Errorf("%q got %q, but %q got %q", spellings[0], want, g, got)
			}
		}
	}
	day, _ := Anonymize("DN: 01/02/1990", WithContextDetection(), WithKey(c))
	otherDay, _ := Anonymize("DN: 02/01/1990", WithContextDetection(), WithKey(c))
	if day == otherDay {
		t.Error("different dates got the same pseudonym")
	}
}

// Texts come from outside: repetitive input must not hang the application. With 8
// times more text, a linear search takes about 8 times longer, and a quadratic
// one, 64.
func TestContextWithHostileInput(t *testing.T) {
	measure := func(part string, size int) time.Duration {
		in := strings.Repeat(part, size/len(part))
		// The clock may only advance every 1 to 16 ms on Windows, so one run is not enough.
		start, runs := time.Now(), 0
		for time.Since(start) < 40*time.Millisecond {
			Anonymize(in, WithContextDetection())
			runs++
		}
		return time.Since(start) / time.Duration(runs)
	}
	for _, part := range []string{"A", "Maria CPF ", "nome ", "cliente CPF ", "Rua ", "4111 ", "nome: ", "Maria"} {
		short, long := measure(part, 1_000), measure(part, 8_000)
		// A busy machine makes some runs slow, but not all of them.
		for i := 0; i < 20 && long > 30*short; i++ {
			if d := measure(part, 8_000); d < long {
				long = d
			}
		}
		if long > 30*short {
			t.Errorf("%q: %v with 1 KB and %v with 8 KB", part, short, long)
		}
	}
}

func FuzzRoundTripWithContext(f *testing.F) {
	f.Add("cliente João da Silva, Rua das Flores, 12, mora em Campinas, nascido em 01/02/1990")
	f.Add("ção nome: Ana\xff CEP 01310-100")
	f.Fuzz(func(t *testing.T, in string) {
		out, s := Anonymize(in, WithContextDetection())
		if back := s.Restore(out); back != in {
			t.Errorf("input %q, output %q, restored %q", in, out, back)
		}
	})
}

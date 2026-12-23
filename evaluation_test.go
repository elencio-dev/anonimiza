package anonimiza

import "testing"

// Synthetic corpus. Each item lists the data that should be found. It purposely
// includes formats that the current version does not recognize, so that the rate
// published in the README does not hide the limitations.
type example struct {
	text string
	data []string
	// contextOnly lists data that only WithContextDetection looks for.
	contextOnly []string
}

var corpus = []example{
	{"Meu CPF é 529.982.247-25, pode conferir?", []string{"529.982.247-25"}, nil},
	{"cpf 52998224725 nome Ana", []string{"52998224725"}, []string{"Ana"}},
	{"documento: 529 982 247 25", []string{"529 982 247 25"}, nil},
	{"CPF 529982247-25", []string{"529982247-25"}, nil},
	{"Paciente 111.444.777-35 e titular 529.982.247-25", []string{"111.444.777-35", "529.982.247-25"}, nil},
	{`{"cpf":"11144477735","tel":"21998765432"}`, []string{"11144477735", "21998765432"}, nil},
	{"NF para 11.222.333/0001-81", []string{"11.222.333/0001-81"}, nil},
	{"fornecedor 11222333/0001-81", []string{"11222333/0001-81"}, nil},
	{"novo CNPJ 12.ABC.345/01DE-35", []string{"12.ABC.345/01DE-35"}, nil},
	{"me liga no 11 98765 4321", []string{"11 98765 4321"}, nil},
	{"whats: 11 9 8765-4321", []string{"11 9 8765-4321"}, nil},
	{"tel. 011 3333-4444", []string{"011 3333-4444"}, nil},
	{"SAC (85)32221111", []string{"(85)32221111"}, nil},
	{"+5521998765432", []string{"+5521998765432"}, nil},
	{"contato: maria_souza@prefeitura.sp.gov.br", []string{"maria_souza@prefeitura.sp.gov.br"}, nil},
	{"<jose@exemplo.com>;ana@exemplo.com", []string{"jose@exemplo.com", "ana@exemplo.com"}, nil},
	{"chave pix 123e4567-e89b-42d3-a456-426614174000", []string{"123e4567-e89b-42d3-a456-426614174000"}, nil},
	{"pix 71988887777 em nome de João", []string{"71988887777"}, []string{"João"}},
	// Known limitations.
	{"meu cpf é cinco dois nove, nove oito dois, dois quatro sete, dois cinco", []string{"cinco dois nove, nove oito dois, dois quatro sete, dois cinco"}, nil},
	{"liga no 987654321", []string{"987654321"}, nil},
	{"email: ana arroba exemplo ponto com", []string{"ana arroba exemplo ponto com"}, nil},
	{"fixo 3333-4444", []string{"3333-4444"}, nil},
	{"tel 1133334444", []string{"1133334444"}, nil},
	{"cpf 5.2.9.9.8.2.2.4.7.2.5", []string{"5.2.9.9.8.2.2.4.7.2.5"}, nil},
	// Texts without personal data.
	{"pedido 48213377 enviado em 2026-12-23T10:31:00Z", nil, nil},
	{"versão 1.24.3, build 20261223103100", nil, nil},
	{"total de R$ 12.345.678,90 em 12x", nil, nil},
	{"commit 9fceb02d0ae598e95dc970b74767f19372d61af8", nil, nil},
	{"CEP 01310-100, Av. Paulista, 1578", nil, []string{"01310-100", "Av. Paulista, 1578"}},
	{"rastreio BR123456789BR", nil, nil},
	{"epoch 1734950000 e 1734950000123", nil, nil},
	{"use @decorator e user@localhost", nil, nil},
	{"0800 123 4567", nil, nil},
	{"cartão final 4321, protocolo 2026000123456", nil, nil},
	{"request 6f1c2b9e-3d4a-4b5c-8d6e-7f8091a2b3c4 falhou", nil, nil},
}

// Texts with data that only WithContextDetection looks for, written before it.
var contextCorpus = []example{
	{"Prezado Sr. Carlos Eduardo Nogueira, segue a fatura.", []string{"Carlos Eduardo Nogueira"}, nil},
	{"Paciente: Francisca Lima. Alergia a dipirona.", []string{"Francisca Lima"}, nil},
	{"Olá, me chamo Bruno e meu CPF é 529.982.247-25", []string{"Bruno", "529.982.247-25"}, nil},
	{"A titular Joana de Souza e Silva autorizou o débito.", []string{"Joana de Souza e Silva"}, nil},
	{"Pedro Henrique Alves pediu cancelamento ontem", []string{"Pedro Henrique Alves"}, nil},
	{"user=jsilva nome=\"Marcos Paulo Reis\" status=ok", []string{"Marcos Paulo Reis"}, nil},
	{"Funcionária Beatriz Ramos, nascida em 14/07/1988, mora em Belo Horizonte", []string{"Beatriz Ramos", "14/07/1988", "Belo Horizonte"}, nil},
	{"Endereço: Rua Marechal Deodoro, 455, sala 12, Curitiba", []string{"Rua Marechal Deodoro, 455, sala 12", "Curitiba"}, nil},
	{"Avenida Brasil, 2000 - CEP 21040-360", []string{"Avenida Brasil, 2000", "21040-360"}, nil},
	{"Praça da Sé, s/n, São Paulo", []string{"Praça da Sé", "São Paulo"}, nil},
	{"identidade 1.234.567 expedida em 2010", []string{"1.234.567"}, nil},
	{"RG: MG-12.345.678", []string{"MG-12.345.678"}, nil},
	{"DN: 1990-05-20", []string{"1990-05-20"}, nil},
	{"paguei com o cartão 5555-5555-5555-4444", []string{"5555-5555-5555-4444"}, nil},
	{"Resido em Porto Alegre desde 2019", []string{"Porto Alegre"}, nil},
	{"o cliente joão da silva não respondeu", []string{"joão da silva"}, nil},
	{"Falei com a Marina hoje cedo", []string{"Marina"}, nil},
	{"Thaynara Vasconcelos assinou o contrato", []string{"Thaynara Vasconcelos"}, nil},
	{"Atenciosamente,\nRicardo Moraes\nDiretor", []string{"Ricardo Moraes"}, nil},
	{"mandar para a R. Sete de Setembro 88 casa 2", []string{"R. Sete de Setembro 88 casa 2"}, nil},
	// Texts without personal data.
	{"O Cliente deve ler o Contrato de Prestação de Serviços.", nil, nil},
	{"O cliente Premium tem desconto na Black Friday.", nil, nil},
	{"O Senado Federal aprovou a Lei Geral de Proteção de Dados.", nil, nil},
	{"Usuário Administrador criado com sucesso", nil, nil},
	{"Prazo de 10/01/2026 a 20/01/2026", nil, nil},
	{"O responsável Técnico deve assinar", nil, nil},
	{"Santa Maria e São José venceram ontem", nil, nil},
	{"Nome: campo obrigatório", nil, nil},
	{"A rua estava vazia e a avenida, cheia", nil, nil},
	{"Lote 1234567890123456 aprovado", nil, nil},
}

func TestEvaluation(t *testing.T) {
	all := append(append([]example{}, corpus...), contextCorpus...)
	t.Run("default", func(t *testing.T) { evaluate(t, corpus, false, 0.90, 0.75) })
	t.Run("context", func(t *testing.T) { evaluate(t, all, true, 0.80, 0.75) })
}

func evaluate(t *testing.T, examples []example, contextual bool, minPrecision, minRecall float64) {
	var right, falsePositives, missed int
	for _, c := range examples {
		missing := map[string]bool{}
		for _, d := range c.data {
			missing[d] = true
		}
		if contextual {
			for _, d := range c.contextOnly {
				missing[d] = true
			}
		}
		for _, a := range detect(c.text, &settings{contextual: contextual}) {
			v := c.text[a.start:a.end]
			if missing[v] {
				right++
				delete(missing, v)
			} else {
				falsePositives++
				t.Logf("false positive: %s %q in %q", a.kind, v, c.text)
			}
		}
		for d := range missing {
			missed++
			t.Logf("false negative: %q", d)
		}
	}
	precision := float64(right) / float64(right+falsePositives)
	recall := float64(right) / float64(right+missed)
	f1 := 2 * precision * recall / (precision + recall)
	t.Logf("right=%d false positives=%d false negatives=%d precision=%.1f%% recall=%.1f%% F1=%.1f%%",
		right, falsePositives, missed, 100*precision, 100*recall, 100*f1)
	if precision < minPrecision || recall < minRecall {
		t.Error("detection quality dropped")
	}
}

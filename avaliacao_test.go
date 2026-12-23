package anonimiza

import "testing"

// Corpus sintético. Cada item lista os dados que deveriam ser encontrados.
// Ele inclui de propósito formatos que a versão atual não reconhece, para que
// a taxa publicada no README não esconda as limitações.
var corpus = []struct {
	texto string
	dados []string
}{
	{"Meu CPF é 529.982.247-25, pode conferir?", []string{"529.982.247-25"}},
	{"cpf 52998224725 nome Ana", []string{"52998224725"}},
	{"documento: 529 982 247 25", []string{"529 982 247 25"}},
	{"CPF 529982247-25", []string{"529982247-25"}},
	{"Paciente 111.444.777-35 e titular 529.982.247-25", []string{"111.444.777-35", "529.982.247-25"}},
	{`{"cpf":"11144477735","tel":"21998765432"}`, []string{"11144477735", "21998765432"}},
	{"NF para 11.222.333/0001-81", []string{"11.222.333/0001-81"}},
	{"fornecedor 11222333/0001-81", []string{"11222333/0001-81"}},
	{"novo CNPJ 12.ABC.345/01DE-35", []string{"12.ABC.345/01DE-35"}},
	{"me liga no 11 98765 4321", []string{"11 98765 4321"}},
	{"whats: 11 9 8765-4321", []string{"11 9 8765-4321"}},
	{"tel. 011 3333-4444", []string{"011 3333-4444"}},
	{"SAC (85)32221111", []string{"(85)32221111"}},
	{"+5521998765432", []string{"+5521998765432"}},
	{"contato: maria_souza@prefeitura.sp.gov.br", []string{"maria_souza@prefeitura.sp.gov.br"}},
	{"<jose@exemplo.com>;ana@exemplo.com", []string{"jose@exemplo.com", "ana@exemplo.com"}},
	{"chave pix 123e4567-e89b-42d3-a456-426614174000", []string{"123e4567-e89b-42d3-a456-426614174000"}},
	{"pix 71988887777 em nome de João", []string{"71988887777"}},
	// Limitações conhecidas.
	{"meu cpf é cinco dois nove, nove oito dois, dois quatro sete, dois cinco", []string{"cinco dois nove, nove oito dois, dois quatro sete, dois cinco"}},
	{"liga no 987654321", []string{"987654321"}},
	{"email: ana arroba exemplo ponto com", []string{"ana arroba exemplo ponto com"}},
	{"fixo 3333-4444", []string{"3333-4444"}},
	{"tel 1133334444", []string{"1133334444"}},
	{"cpf 5.2.9.9.8.2.2.4.7.2.5", []string{"5.2.9.9.8.2.2.4.7.2.5"}},
	// Textos sem dados pessoais.
	{"pedido 48213377 enviado em 2026-12-23T10:31:00Z", nil},
	{"versão 1.24.3, build 20261223103100", nil},
	{"total de R$ 12.345.678,90 em 12x", nil},
	{"commit 9fceb02d0ae598e95dc970b74767f19372d61af8", nil},
	{"CEP 01310-100, Av. Paulista, 1578", nil},
	{"rastreio BR123456789BR", nil},
	{"epoch 1734950000 e 1734950000123", nil},
	{"use @decorator e user@localhost", nil},
	{"0800 123 4567", nil},
	{"cartão final 4321, protocolo 2026000123456", nil},
	{"request 6f1c2b9e-3d4a-4b5c-8d6e-7f8091a2b3c4 falhou", nil},
}

func TestAvaliacao(t *testing.T) {
	var certos, falsos, perdidos int
	for _, c := range corpus {
		faltam := map[string]bool{}
		for _, d := range c.dados {
			faltam[d] = true
		}
		for _, a := range detectar(c.texto, nil) {
			v := c.texto[a.inicio:a.fim]
			if faltam[v] {
				certos++
				delete(faltam, v)
			} else {
				falsos++
				t.Logf("falso positivo: %s %q em %q", a.tipo, v, c.texto)
			}
		}
		for d := range faltam {
			perdidos++
			t.Logf("não detectado: %q", d)
		}
	}
	precisao := float64(certos) / float64(certos+falsos)
	cobertura := float64(certos) / float64(certos+perdidos)
	t.Logf("certos=%d falsos=%d perdidos=%d precisão=%.1f%% cobertura=%.1f%%",
		certos, falsos, perdidos, 100*precisao, 100*cobertura)
	if precisao < 0.90 || cobertura < 0.75 {
		t.Error("a qualidade da detecção caiu")
	}
}

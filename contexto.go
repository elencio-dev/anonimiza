package anonimiza

import (
	"regexp"
	"strings"
)

// ComContexto liga também a detecção por contexto: Nome, Cidade, Endereco, CEP,
// RG, Nascimento e Cartao. Ela se apoia nas palavras ao redor e erra mais que a
// detecção por formato. Use Ignorar para desligar tipos específicos.
func ComContexto() Opcao {
	return func(s *Sessao) { s.contexto = true }
}

// As repetições das expressões têm limite para que textos hostis não tornem a
// busca quadrática.
const (
	esp     = `[ \t\x{00A0}]{1,3}`
	palavra = `\p{Lu}(?:[\p{L}'’\-]{0,30}\p{L}|\.)`
	ligacao = `(?:(?:d[aeo]s?|D[AEO]S?|e|E)` + esp + `)?`
	proprio = palavra + `(?:` + esp + ligacao + palavra + `){0,7}`

	// rotulo separa um gatilho do dado, como em `nome: Ana` e `"nome":"Ana"`.
	rotulo = `["']?\s{0,3}[:=]\s{0,3}["']?`

	gatilhoNome = `(?i:nome(?:[ _]?completo)?|client[ea]|paciente|titular|benefici[áa]ri[oa]|respons[áa]vel|` +
		`funcion[áa]ri[oa]|colaboradora?|alun[oa]|usu[áa]ri[oa]|motorista|senhora?|sra?|dra?|dona|` +
		`nome é|chamo|chama-se|em nome d[eoa]|atenciosamente)`

	gatilhoCidade = `(?i:(?:resid[eo]|residente|mor[ao]|moradora?|natural|nascid[oa])\s{1,3}(?:em|de|d[ao]|n[ao])\s{1,3}|` +
		`cidade(?:\s{1,3}de\s{1,3}|` + rotulo + `))`

	parteDeRua = `(?:` + palavra + `|\p{Lu}|[0-9]{1,2}\b)`
	rua        = `(?:(?i:rua|avenida|av|travessa|alameda|praça|praca|rodovia|estrada)` + esp + `|(?i:r|av|rod)\.[ ]?)` +
		ligacao + parteDeRua + `(?:` + esp + ligacao + parteDeRua + `){0,7}` +
		`(?:[ ,]{1,3}(?i:n(?:úmero|[º°o])?\.?[ ]?)?[0-9]{1,6})?` +
		`(?:[ ,\-]{1,3}(?i:apto|apartamento|ap|bloco|bl|casa|sala|conjunto|cj|lote|quadra)\.?[ ]?(?:[0-9]{1,5}[A-Z]?|[A-Z])\b){0,3}`

	numeroRG = `(?i:rg|registro geral|identidade)["']?\s{0,3}(?i:n[º°o]?\.?)?\s{0,3}[:=]?\s{0,3}["']?` +
		`((?:[A-Z]{2}[\- ]?)?[0-9]{1,3}\.?[0-9]{3}\.?[0-9]{3}(?:-?[0-9Xx])?)`

	mes  = `(?i:janeiro|fevereiro|março|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro)`
	data = `[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{1,2}[/.\-][0-9]{1,2}[/.\-](?:[0-9]{4}|[0-9]{2})|` +
		`[0-9]{1,2}[º°]?` + esp + `de` + esp + mes + esp + `(?:de` + esp + `)?[0-9]{4}`
	nascimento = `(?i:nascid[oa]\s{1,3}(?:em|no dia|a)\s{1,3}|(?:nascimento|nasc\.?|dn)(?:` + rotulo + `|\s{1,3}))(` + data + `)`
)

var detectorCartao = detector{tipo: Cartao, contextual: true, exige: digitos,
	re:     regexp.MustCompile(`[2-6][0-9]{3}[ \-]?[0-9]{4}[ \-]?[0-9]{4}[ \-]?[0-9]{4}|3[47][0-9]{2}[ \-]?[0-9]{6}[ \-]?[0-9]{5}`),
	aceita: isoladoE(digito, luhn)}

// A ordem define a prioridade. O endereço vem depois do CEP, que pode estar
// colado a ele, e antes dos nomes, que aparecem em ruas.
var detectoresDeContexto = []detector{
	{tipo: CEP, contextual: true, exige: digitos,
		re:     regexp.MustCompile(`[0-9]{2}\.?[0-9]{3}-[0-9]{3}`),
		aceita: isoladoE(digito, qualquer)},
	{tipo: CEP, contextual: true, exige: digitos,
		re:     regexp.MustCompile(`(?i:cep)(?:` + rotulo + `|\s{1,3})([0-9]{8})`),
		aceita: isoladoE(digito, qualquer)},
	{tipo: RG, contextual: true, exige: digitos,
		re:     regexp.MustCompile(numeroRG),
		aceita: isoladoE(digito, qualquer)},
	{tipo: Nascimento, contextual: true, exige: digitos,
		re:     regexp.MustCompile(nascimento),
		aceita: isoladoE(digito, qualquer)},
	{tipo: Endereco, contextual: true,
		re:     regexp.MustCompile(rua),
		aceita: isoladoE(alfanumerico, qualquer)},
	{tipo: Cidade, contextual: true,
		re:      regexp.MustCompile(gatilhoCidade + `(` + proprio + `)`),
		recorta: antesDeRotulo,
		aceita:  isoladoE(alfanumerico, qualquer)},
	{tipo: Nome, contextual: true,
		re:      regexp.MustCompile(gatilhoNome + `(?:` + rotulo + `|[.,]?\s{1,3})(` + proprio + `)`),
		recorta: antesDeRotulo,
		aceita:  isoladoE(alfanumerico, qualquer)},
	// Sem gatilho, só um prenome comum seguido de sobrenome.
	{tipo: Nome, contextual: true,
		re:      regexp.MustCompile(`(?:` + prenomes() + `)(?:` + esp + ligacao + palavra + `){1,7}`),
		recorta: antesDeRotulo,
		aceita:  isoladoE(alfanumerico, func(s string) bool { return strings.ContainsAny(s, " \t\u00a0") })},
}

// naoSaoNomes reúne palavras com inicial maiúscula que costumam vir depois de um
// gatilho ou de um nome sem fazer parte dele.
var naoSaoNomes = conjunto(`cpf cnpj rg cep cnh pix email e-mail telefone tel fone celular contato
	endereço endereco nome data nascimento idade cidade estado bairro sexo profissão cargo status id código
	cliente paciente titular responsável usuário senhor senhora sr sra dr dra sr. sra. dr. dra.
	rua avenida av av. final novo nova vip premium técnico administrador admin legal financeiro
	pedido contrato não sim presidente diretor diretora`)

func conjunto(palavras string) map[string]bool {
	c := map[string]bool{}
	for _, p := range strings.Fields(palavras) {
		c[p] = true
	}
	return c
}

var rePalavra = regexp.MustCompile(palavra)

// antesDeRotulo informa onde termina o nome próprio, sem palavras que não fazem
// parte dele, como em "João Silva CPF".
func antesDeRotulo(s string) int {
	fim := 0
	for _, m := range rePalavra.FindAllStringIndex(s, -1) {
		if naoSaoNomes[strings.ToLower(s[m[0]:m[1]])] {
			break
		}
		fim = m[1]
	}
	return fim
}

// luhn confere o dígito verificador de cartões.
func luhn(s string) bool {
	s = somente(s, digito)
	soma := 0
	for i := range s {
		d := int(s[len(s)-1-i] - '0')
		if i%2 == 1 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		soma += d
	}
	return soma%10 == 0
}

// prenomes devolve as alternativas da expressão que reconhece prenomes comuns no
// Brasil, com inicial maiúscula ou só em maiúsculas.
func prenomes() string {
	lista := strings.Fields(`Adriana Adriano Alessandra Alexandre Aline Amanda Ana Anderson André Andre
		Andréia Andreia Antônia Antonia Antônio Antonio Arthur Artur Beatriz Bernardo Bianca Bruna Bruno
		Caio Camila Carla Carlos Carolina Cecília Cecilia Célia Celia César Cesar Cláudia Claudia Cláudio
		Claudio Cristiane Cristina Daniel Daniela Danilo Débora Debora Diego Diogo Douglas Edson Eduarda
		Eduardo Elaine Eliane Elisa Emerson Enzo Fabiana Fábio Fabio Felipe Fernanda Fernando Flávia Flavia
		Flávio Flavio Francisca Francisco Gabriel Gabriela Geraldo Gilberto Giovana Guilherme Gustavo Heitor
		Helena Henrique Igor Isabel Isabela Jéssica Jessica Joana João Joao Joaquim Jorge José Jose Josefa
		Júlia Julia Juliana Júlio Julio Karina Larissa Laura Leandro Leonardo Letícia Leticia Lívia Livia
		Lorena Lucas Lúcia Lucia Luciana Luciano Luís Luis Luiz Luiza Manuela Marcela Marcelo Márcia Marcia
		Márcio Marcio Marcos Maria Mariana Marina Mário Mario Marta Mateus Matheus Maurício Mauricio Miguel
		Mônica Monica Natália Natalia Nicolas Patrícia Patricia Paula Paulo Pedro Priscila Rafael Rafaela
		Raimunda Raimundo Raquel Regina Renata Renato Ricardo Roberta Roberto Rodrigo Rogério Rogerio Ronaldo
		Rosângela Rosangela Samuel Sandra Sebastião Sebastiao Sérgio Sergio Silvia Sílvia Simone Sônia Sonia
		Tatiana Thaís Thais Theo Thiago Tiago Valentina Vanessa Vera Vinícius Vinicius Vitor Victor Vitória
		Viviane Wellington William Yasmin`)
	return strings.Join(lista, "|") + "|" + strings.ToUpper(strings.Join(lista, "|"))
}

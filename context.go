package anonimiza

import (
	"regexp"
	"strings"
)

// WithContextDetection also detects Name, City, Address, CEP, RG, BirthDate and
// Card. Most of them rely on the surrounding words, so they are wrong more often
// than the default kinds. Use Ignore to turn off specific ones.
func WithContextDetection() Option {
	return func(s *settings) { s.contextual = true }
}

// Repetitions in the expressions are bounded so that hostile texts cannot make the
// search quadratic.
const (
	space      = `[ \t\x{00A0}]{1,3}`
	word       = `(?:d['’])?\p{Lu}(?:[\p{L}\p{M}'’\-]{0,30}[\p{L}\p{M}]|\.)`
	connector  = `(?:(?:d[aeo]s?|D[AEO]S?|e|E|de la|del|di|von|van)` + space + `)?`
	properName = word + `(?:` + space + connector + word + `){0,7}`

	// label separates a trigger from the data, as in `nome: Ana` and `"nome":"Ana"`.
	label = `["']?\s{0,3}[:=]\s{0,3}["']?`

	nameTrigger = `(?i:nome(?:[ _]?completo)?|client[ea]|paciente|titular|benefici[áa]ri[oa]|respons[áa]vel|` +
		`funcion[áa]ri[oa]|colaboradora?|alun[oa]|usu[áa]ri[oa]|motorista|senhora?|sra?|dra?|dona|` +
		`nome é|chamo|chama-se|em nome d[eoa]|atenciosamente)`

	cityTrigger = `(?i:(?:resid[eo]|residente|mor[ao]|moradora?|natural|nascid[oa])\s{1,3}(?:em|de|d[ao]|n[ao])\s{1,3}|` +
		`cidade(?:\s{1,3}de\s{1,3}|` + label + `))`

	streetWord = `(?:` + word + `|\p{Lu}|[0-9]{1,2}\b)`
	street     = `(?:(?i:rua|avenida|av|travessa|alameda|praça|praca|rodovia|estrada)` + space + `|(?i:r|av|rod)\.[ ]?)` +
		connector + streetWord + `(?:` + space + connector + streetWord + `){0,7}` +
		`(?:[ ,]{1,3}(?i:n(?:úmero|[º°o])?\.?[ ]?)?(?:[0-9]{1,3}(?:\.[0-9]{3})+|[0-9]{1,6}(?:-?[A-Z]\b)?))?` +
		`(?:[ ,\-]{1,3}(?i:apto|apartamento|ap|bloco|bl|casa|sala|conjunto|cj|lote|quadra)\.?[ ]?(?:[0-9]{1,5}[A-Z]?|[A-Z])\b){0,3}`

	rgNumber = `(?i:rg|registro geral|identidade)["']?\s{0,3}(?i:n[º°o]?\.?)?\s{0,3}[:=]?\s{0,3}["']?` +
		`((?:[A-Z]{2}[\- ]?)?[0-9]{1,3}\.?[0-9]{3}\.?[0-9]{3}(?:-?[0-9Xx])?)`

	month = `(?i:janeiro|fevereiro|março|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro)`
	date  = `[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{1,2}[/.\-][0-9]{1,2}[/.\-](?:[0-9]{4}|[0-9]{2})|` +
		`[0-9]{1,2}[º°]?` + space + `de` + space + month + space + `(?:de` + space + `)?[0-9]{4}`
	birthDate = `(?i:nascid[oa]\s{1,3}(?:em|no dia|a)\s{1,3}|(?:nascimento|nasc\.?|dn)(?:` + label + `|\s{1,3}))(` + date + `)`
)

var cardDetector = detector{kind: Card, contextual: true, requires: digits,
	re:     regexp.MustCompile(`[2-6][0-9]{3}[ .\-]?[0-9]{4}[ .\-]?[0-9]{4}[ .\-]?[0-9]{4}|3[47][0-9]{2}[ .\-]?[0-9]{6}[ .\-]?[0-9]{5}`),
	accept: isolatedAnd(isDigit, luhn)}

// The order sets the priority. Addresses come after CEP, which may be right next
// to them, and before names, which appear in streets.
var contextDetectors = []detector{
	{kind: CEP, contextual: true, requires: digits,
		re:     regexp.MustCompile(`[0-9]{2}\.?[0-9]{3}-[0-9]{3}`),
		accept: isolatedAnd(isDigit, anything)},
	{kind: CEP, contextual: true, requires: digits,
		re:     regexp.MustCompile(`(?i:cep)(?:` + label + `|\s{1,3})([0-9]{8})`),
		accept: isolatedAnd(isDigit, anything)},
	{kind: RG, contextual: true, requires: digits,
		re:     regexp.MustCompile(rgNumber),
		accept: isolatedAnd(isDigit, anything)},
	{kind: BirthDate, contextual: true, requires: digits,
		re:     regexp.MustCompile(birthDate),
		accept: isolatedAnd(isDigit, anything)},
	{kind: Address, contextual: true,
		re:     regexp.MustCompile(street),
		accept: isolatedAnd(isAlnum, anything)},
	{kind: City, contextual: true,
		re:     regexp.MustCompile(cityTrigger + `(` + properName + `)`),
		trim:   endOfName,
		accept: isolatedAnd(isAlnum, anything)},
	{kind: Name, contextual: true,
		re:     regexp.MustCompile(nameTrigger + `(?:` + label + `|[.,]?\s{1,3})(` + properName + `)`),
		trim:   endOfName,
		accept: isolatedAnd(isAlnum, anything)},
	// Without a trigger, only a common first name followed by a surname.
	{kind: Name, contextual: true,
		re:     regexp.MustCompile(`(?:` + firstNames() + `)(?:` + space + connector + word + `){1,7}`),
		trim:   endOfName,
		accept: isolatedAnd(isAlnum, func(s string) bool { return strings.ContainsAny(s, " \t\u00a0") })},
}

// notNames holds capitalized words that often follow a trigger or a name without
// being part of it.
var notNames = set(`cpf cnpj rg cep cnh pix email e-mail telefone tel fone celular contato
	endereço endereco nome data nascimento idade cidade estado bairro sexo profissão cargo status id código
	cliente paciente titular responsável usuário senhor senhora sr sra dr dra sr. sra. dr. dra.
	rua avenida av av. pedido contrato não sim presidente diretor diretora`)

// notFirstNames only rejects a candidate in the first position, since these are
// also surnames, as in "Ana Novo".
var notFirstNames = set(`final novo nova vip premium técnico administrador admin legal financeiro`)

func set(words string) map[string]bool {
	c := map[string]bool{}
	for _, p := range strings.Fields(words) {
		c[p] = true
	}
	return c
}

var reWord = regexp.MustCompile(word)

// endOfName returns where the proper name ends, without words that are not part of
// it, as in "João Silva CPF".
func endOfName(s string) int {
	end := 0
	for _, m := range reWord.FindAllStringIndex(s, -1) {
		p := strings.ToLower(s[m[0]:m[1]])
		if notNames[p] || end == 0 && notFirstNames[p] {
			break
		}
		end = m[1]
	}
	return end
}

// luhn verifies the check digit of cards.
func luhn(s string) bool {
	s = only(s, isDigit)
	sum := 0
	for i := range s {
		d := int(s[len(s)-1-i] - '0')
		if i%2 == 1 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return sum%10 == 0
}

// firstNames returns the alternatives of the expression that matches first names
// common in Brazil, capitalized or in upper case.
func firstNames() string {
	list := strings.Fields(`Adriana Adriano Alessandra Alexandre Aline Amanda Ana Anderson André Andre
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
	return strings.Join(list, "|") + "|" + strings.ToUpper(strings.Join(list, "|"))
}

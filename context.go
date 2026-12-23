package anonimiza

import (
	"regexp"
	"sort"
	"strings"
)

// WithContextDetection also detects names, addresses, cities, documents and the other
// kinds listed after Pix. Most of them rely on the surrounding words, so they are
// wrong more often than the default kinds. Use Ignore to turn off specific ones.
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

	number = `["']?(?:\s{1,3}(?i:sob o\s))?\s{0,3}(?i:n[º°o]\.?|n\.|número|numero)?(?:` + label + `|\s{0,3})`

	// Only abbreviations are followed by a period, and only headings and closings by a
	// new line. Otherwise, the next word just starts another sentence.
	nameTrigger = `(?:(?i:sra?|dra?)\.?[ \t\x{00A0}]{1,3}|` +
		`(?i:nome(?:[ _]?completo)?|atenciosamente|cordialmente)[.,]?\s{1,3}|` +
		`(?m:^[ \t]{0,8})(?:` + nameWords + `)[ \t]{0,3}:?[ \t]{0,3}\r?\n[ \t]{0,8}|` + // label above the value
		`(?:` + nameWords + `)(?:` + label + `|,?` + space + `))`

	nameWords = `(?i:nome(?:[ _]?completo)?|nome d[oa] [\p{L}]{3,20}|autora?|ré|réu|testemunha|contratante|contratad[oa]|locat[áa]ri[oa]|` +
		`locadora?|propriet[áa]ri[oa]|favorecid[oa]|advogad[oa]|requerente|requerid[oa]|trabalhadora?|m[ée]dic[oa]|` +
		`client[ea]|paciente|titular|benefici[áa]ri[oa]|respons[áa]vel|` +
		`funcion[áa]ri[oa]|colaboradora?|espos[oa]|marido|companheir[oa]|filh[oa]|irmão|irmã|mãe|sobrinh[oa]|net[oa]|cunhad[oa]|ti[oa]|avó|avô|vó|vô|prim[oa]|sogr[oa]|padrinho|madrinha|vizinh[oa]|(?:meu|minha) amig[oa]|namorad[oa]|noiv[oa]|alun[oa]|usu[áa]ri[oa]|motorista|senhora?|sra?|dra?|dona|` +
		`nome é|chamo|chama-se|em nome d[eoa])`

	cityTrigger = `(?i:(?:resid[eo]|residente|mor[ao]|moradora?|natural|nascid[oa]|nasci|nasceu|domiciliad[oa]|viv[eo]|vim|trabalh[oa])\s{1,3}(?:em|de|d[ao]|n[ao])\s{1,3}|` +
		`cidade(?:\s{1,3}de\s{1,3}|` + label + `))`

	streetWord = `(?:` + word + `|\p{Lu}|[0-9]{1,2}\b)`
	street     = `(?:(?i:rua|avenida|av|travessa|alameda|praça|praca|rodovia|estrada)` + space + `|(?i:r|av|rod)\.[ ]?)` +
		connector + streetWord + `(?:` + space + connector + streetWord + `){0,7}` +
		`(?:[ ,]{1,3}(?i:n(?:úmero|[º°o])?\.?[ ]?)?(?:[0-9]{1,3}(?:\.[0-9]{3})+|[0-9]{1,6}(?:-?[A-Z]\b)?))?` +
		`(?:[ ,\-]{1,3}(?i:apto|apartamento|ap|bloco|bl|casa|sala|conjunto|cj|lote|quadra)\.?[ ]?(?:[0-9]{1,5}[A-Z]?|[A-Z])\b){0,3}`

	// In lower case, the number is required, after a comma or "nº".
	lowerStreet = `(?i:rua|avenida|av\.|travessa|alameda|praça|praca|estrada)(?:` + space + `[\p{L}\p{M}0-9'’.º°]{1,20}){1,6}` +
		`(?:,[ ]{0,2}|[ ](?i:n[º°o]\.?|número)[ ]?)(?i:n[º°o]?\.?[ ]?)?[0-9]{1,6}\b` +
		`(?:[ ,\-]{1,3}(?i:apto|apartamento|ap|bloco|bl|casa|sala|conjunto|cj|lote|quadra)\.?[ ]?(?:[0-9]{1,5}[A-Za-z]?|[A-Za-z])\b){0,3}`

	// PA before a number is blood pressure.
	state = `(?:(?:AC|AL|AP|AM|BA|CE|DF|ES|GO|MA|MT|MS|MG|PB|PR|PE|PI|RJ|RN|RS|RO|RR|SC|SP|SE|TO)\b|PA(?:$|[^\p{L}\p{N} :]| [^0-9]|:? ?$))`

	rgNumber = `(?i:rg|registro geral|identidade)["']?\s{0,3}(?i:n[º°o]?\.?)?\s{0,3}[:=]?\s{0,3}["']?` +
		`((?:[A-Z]{2}[\- ]?)?[0-9]{1,3}\.?[0-9]{3}\.?[0-9]{3}(?:-?[0-9Xx])?)`

	month = `(?i:janeiro|fevereiro|março|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro)`
	date  = `[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{1,2}[/.\-][0-9]{1,2}[/.\-](?:[0-9]{4}|[0-9]{2})|` +
		`[0-9]{1,2}[º°]?` + space + `de` + space + month + space + `(?:de` + space + `)?[0-9]{4}`
	birthDate = `(?i:(?:nascid[oa]|nasci|nasceu)\s{1,3}(?:em|no dia|a)\s{1,3}|(?:nascimento|nasc\.?|dn)(?:` + label + `|\s{1,3}))(` + date + `)`
)

// announcedDetectors find numbers that only a word before them identifies. They come
// first because the numbers could be taken for a CPF or a phone.
var announcedDetectors = []detector{
	announcedBy(PIS, `(?:pis|pasep|nis|nit)(?:/(?:pis|pasep|nis|nit))?`, `[0-9]{3}\.?[0-9]{5}\.?[0-9]{2}-?[0-9]`),
	announcedBy(CNH, `(?:cnh|habilitação|habilitacao|carteira de motorista)`, `[0-9]{11}`),
	announcedBy(VoterID, `(?:título|titulo)(?: de eleitor| eleitoral)`, `[0-9]{4}[ .]?[0-9]{4}[ .]?[0-9]{4}`),
	announcedBy(Plate, `placas?(?: d[oae] (?:meu |minha |seu |sua )?(?:carro|ve[íi]culo|autom[óo]vel|moto|motocicleta|caminh[ãa]o|caminhonete|van|[ôo]nibus|cliente)){0,2}(?: [ée])?`, `(?i:[a-z]{3})[\- ]?[0-9][0-9A-Ja-j][0-9]{2}`),
	announcedBy(Account, `(?:agência|agencia|ag\.?|conta(?:[ \-]corrente|[ \-]poupança)?|c/c|cc|poupança)`,
		`[0-9]{1,3}(?:\.[0-9]{3}){1,3}-[0-9Xx]|[0-9]{1,12}-[0-9Xx]|[0-9]{4,12}`),
	announcedBy(Passport, `passaporte`, `(?i:[a-z]{2})[0-9]{6}`),
}

// announcedBy returns a contextual detector of a value that comes after a word.
func announcedBy(k Kind, word, value string) detector {
	return detector{kind: k, contextual: true, requires: digits,
		re:     regexp.MustCompile(`(?i:` + word + `)` + number + `(` + value + `)`),
		accept: isolatedAnd(isAlnum, anything)}
}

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
		accept: isolatedAnd(isAlnum, func(s string) bool { return !reHighway.MatchString(s) })},
	{kind: Address, contextual: true, requires: digits,
		re:     regexp.MustCompile(lowerStreet),
		accept: isolatedAnd(isAlnum, anything)},
	{kind: City, contextual: true, requires: "/-,–(",
		re:     regexp.MustCompile(`(` + properName + `)(?:[ ]?[/,\-–][ ]?|[ ]\()` + state),
		accept: isolatedAnd(isAlnum, notAcronym)}, // unlike SSP/SP
	{kind: City, contextual: true, scan: findCitiesAfterAddresses},
	{kind: City, contextual: true,
		re:     regexp.MustCompile(cityTrigger + `(` + properName + `)`),
		trim:   endOfName,
		accept: isolatedAnd(isAlnum, notAcronym)},
	{kind: Name, contextual: true,
		re:     regexp.MustCompile(nameTrigger + `(` + properName + `)`),
		trim:   endOfName,
		accept: isolatedAnd(isAlnum, anything)},
	{kind: Name, contextual: true, scan: findNames},
}

// notAcronym rejects a single word in capital letters.
func notAcronym(s string) bool {
	return len(s) > 6 || strings.Contains(s, " ") || s != strings.ToUpper(s)
}

var reAfterAddress = regexp.MustCompile(`^(?:[ ]?,[ ]?|[ ]?\n)(` + properName + `)`)

// findCitiesAfterAddresses returns what comes right after an address, as in
// "Rua Augusta, 10, São Paulo". After a hyphen it is usually the neighborhood.
func findCitiesAfterAddresses(text string, pos, limit int, accepted []finding) []finding {
	n := sort.Search(len(accepted), func(n int) bool { return accepted[n].end >= pos })
	if n == len(accepted) || accepted[n].end != pos || accepted[n].kind != Address || !isDigit(text[pos-1]) {
		return nil
	}
	m := reAfterAddress.FindStringSubmatchIndex(text[pos:limit])
	if m == nil {
		return nil
	}
	i := pos + m[2]
	f := i + endOfName(text[i:pos+m[3]])
	if i == f || !isolated(text, i, f, isAlnum) || !notAcronym(text[i:f]) {
		return nil
	}
	return []finding{{City, i, f}}
}

// reHighway matches roads known by a code, which are not someone's address.
var reHighway = regexp.MustCompile(`^(?i:rodovia|estrada) [A-Z]{2}\b`)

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
		if notNames[p] || afterNames(withoutAccents.Replace(p)) || end == 0 && (notFirstNames[p] || p == "de" || p == "da" || p == "do") {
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

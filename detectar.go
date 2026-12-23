package anonimiza

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

type achado struct {
	tipo        Tipo
	inicio, fim int
}

type detector struct {
	tipo       Tipo
	contextual bool // só vale nas sessões com ComContexto
	// exige lista caracteres dos quais ao menos um aparece em todo candidato.
	// Sem nenhum deles no texto, a busca é dispensada. Vazio não dispensa.
	exige string
	// re acha os candidatos. Se tiver um grupo, só ele é o dado, e o que vem
	// antes é o gatilho.
	re *regexp.Regexp
	// recorta devolve o tamanho da parte aproveitável do candidato. É opcional.
	recorta func(candidato string) int
	// aceita decide se o candidato texto[i:f] é mesmo um dado pessoal.
	aceita func(texto string, i, f int) bool
}

// sep cobre espaço, ponto e hífen, além das variantes que surgem ao copiar
// de mensageiros e editores (espaço rígido, hífen rígido e travessão curto).
const sep = `[ .\-\x{00A0}\x{2011}\x{2013}]`

const digitos = "0123456789"

// A ordem define a prioridade quando dois padrões disputam o mesmo trecho.
var detectores = append([]detector{
	{tipo: Email, exige: "@",
		re:     regexp.MustCompile(`[\p{L}\p{N}._%+\-]+@(?:[\p{L}\p{N}][\p{L}\p{N}\-]*\.)+\p{L}{2,}`),
		aceita: func(string, int, int) bool { return true }},
	{tipo: Pix, exige: "-",
		re:     regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`),
		aceita: isoladoE(alfanumerico, qualquer)},
	detectorCartao, // antes do telefone, que caberia em parte do número
	{tipo: CNPJ, exige: digitos,
		re:     regexp.MustCompile(`[0-9]{2}` + sep + `?[0-9]{3}` + sep + `?[0-9]{3}[/ ]?[0-9]{4}` + sep + `?[0-9]{2}`),
		aceita: isoladoE(digito, aceitaCNPJ)},
	{tipo: CNPJ, exige: digitos,
		re:     regexp.MustCompile(`[0-9A-Za-z]{2}\.?[0-9A-Za-z]{3}\.?[0-9A-Za-z]{3}/?[0-9A-Za-z]{4}-?[0-9]{2}`),
		aceita: isoladoE(alfanumerico, aceitaCNPJ)},
	{tipo: CPF, exige: digitos,
		re:     regexp.MustCompile(`[0-9]{3}` + sep + `?[0-9]{3}` + sep + `?[0-9]{3}` + sep + `?[0-9]{2}`),
		aceita: isoladoE(digito, aceitaCPF)},
	{tipo: Telefone, exige: digitos,
		re:     regexp.MustCompile(`(?:\+?55` + sep + `?)?(?:\(0?[0-9]{2}\)|0?[0-9]{2})` + sep + `?(?:9` + sep + `?[0-9]{4}|[2-5][0-9]{3})` + sep + `?[0-9]{4}`),
		aceita: aceitaTelefone},
	// Celular sem DDD: só com hífen, para não confundir com outros números.
	{tipo: Telefone, exige: digitos,
		re:     regexp.MustCompile(`9[0-9]{4}[\-\x{2011}\x{2013}][0-9]{4}`),
		aceita: isoladoE(digito, qualquer)},
}, detectoresDeContexto...)

func detectar(texto string, ignorados map[Tipo]bool, contexto bool) []achado {
	var aceitos []achado
	for _, d := range detectores {
		if ignorados[d.tipo] || d.contextual && !contexto {
			continue
		}
		if d.exige != "" && !strings.ContainsAny(texto, d.exige) {
			continue
		}
		// Busca só nos trechos livres entre os achados de maior prioridade.
		var novos []achado
		pos := 0
		for _, a := range aceitos {
			novos = d.procurar(novos, texto, pos, a.inicio)
			pos = a.fim
		}
		novos = d.procurar(novos, texto, pos, len(texto))

		aceitos = append(aceitos, novos...)
		sort.Slice(aceitos, func(a, b int) bool { return aceitos[a].inicio < aceitos[b].inicio })
	}
	return aceitos
}

// procurar acrescenta a novos os achados de texto[pos:limite].
func (d detector) procurar(novos []achado, texto string, pos, limite int) []achado {
	for pos < limite {
		m := d.re.FindStringSubmatchIndex(texto[pos:limite])
		if m == nil {
			break
		}
		inicio, i, f := pos+m[0], pos+m[0], pos+m[1]
		if len(m) > 2 {
			i, f = pos+m[2], pos+m[3]
		}
		if d.recorta != nil {
			f = i + d.recorta(texto[i:f])
		}
		gatilhoColado := inicio < i && inicio > 0 && alfanumerico(texto[inicio-1])
		if f == i || gatilhoColado || !d.aceita(texto, i, f) {
			_, n := utf8.DecodeRuneInString(texto[inicio:])
			pos = inicio + n
			continue
		}
		novos = append(novos, achado{d.tipo, i, f})
		pos = f
	}
	return novos
}

func digito(c byte) bool { return c >= '0' && c <= '9' }

func alfanumericoASCII(c byte) bool {
	return digito(c) || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// alfanumerico trata todo byte não ASCII como parte de uma letra.
func alfanumerico(c byte) bool { return alfanumericoASCII(c) || c >= 0x80 }

// isolado informa se o trecho não está colado a caracteres da classe dada.
func isolado(t string, i, f int, classe func(byte) bool) bool {
	return (i == 0 || !classe(t[i-1])) && (f == len(t) || !classe(t[f]))
}

// isoladoE aceita o trecho que está isolado da classe e que passa em valido.
func isoladoE(classe func(byte) bool, valido func(string) bool) func(string, int, int) bool {
	return func(t string, i, f int) bool { return isolado(t, i, f, classe) && valido(t[i:f]) }
}

func qualquer(string) bool { return true }

func somente(s string, classe func(byte) bool) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if classe(s[i]) {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func todosIguais(s string) bool { return strings.Count(s, s[:1]) == len(s) }

var (
	reMascaraCPF  = regexp.MustCompile(`^[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}$`)
	reMascaraCNPJ = regexp.MustCompile(`^[0-9A-Za-z]{2}\.[0-9A-Za-z]{3}\.[0-9A-Za-z]{3}/[0-9A-Za-z]{4}-[0-9]{2}$`)
)

// Com a máscara completa, o dado é ocultado mesmo com dígito errado: um CPF com
// erro de digitação ainda pode identificar alguém.
func aceitaCPF(s string) bool {
	return reMascaraCPF.MatchString(s) || cpfValido(somente(s, digito))
}

func aceitaCNPJ(s string) bool {
	return reMascaraCNPJ.MatchString(s) || cnpjValido(strings.ToUpper(somente(s, alfanumericoASCII)))
}

func cpfValido(s string) bool {
	return len(s) == 11 && !todosIguais(s) &&
		s[9] == verificador(s[:9], 11) && s[10] == verificador(s[:10], 11)
}

// cnpjValido aceita o formato numérico e o alfanumérico. Nos dois, cada
// caractere vale seu código ASCII menos 48.
func cnpjValido(s string) bool {
	return len(s) == 14 && !todosIguais(s) &&
		s[12] == verificador(s[:12], 9) && s[13] == verificador(s[:13], 9)
}

// verificador calcula o dígito módulo 11, com pesos crescentes da direita para
// a esquerda a partir de 2, reiniciando depois de pesoMax.
func verificador(s string, pesoMax int) byte {
	soma, peso := 0, 2
	for i := len(s) - 1; i >= 0; i-- {
		soma += int(s[i]-'0') * peso
		if peso++; peso > pesoMax {
			peso = 2
		}
	}
	if r := soma % 11; r >= 2 {
		return byte('0' + 11 - r)
	}
	return '0'
}

const ddds = " 11 12 13 14 15 16 17 18 19 21 22 24 27 28 31 32 33 34 35 37 38 " +
	"41 42 43 44 45 46 47 48 49 51 53 54 55 61 62 63 64 65 66 67 68 69 " +
	"71 73 74 75 77 79 81 82 83 84 85 86 87 88 89 91 92 93 94 95 96 97 98 99 "

// semPrefixos tira de um telefone o código do Brasil e o zero de longa distância.
func semPrefixos(digitos string) (numero string, temPais bool) {
	temPais = len(digitos) >= 12 && strings.HasPrefix(digitos, "55")
	if temPais {
		digitos = digitos[2:]
	}
	return strings.TrimPrefix(digitos, "0"), temPais
}

func aceitaTelefone(t string, i, f int) bool {
	if !isolado(t, i, f, digito) {
		return false
	}
	// Parte decimal de um número, como 0.11987654321.
	if i >= 2 && t[i-1] == '.' && digito(t[i-2]) {
		return false
	}
	d := somente(t[i:f], digito)
	semFormato := len(d) == f-i
	d, temPais := semPrefixos(d)
	if len(d) < 10 || !strings.Contains(ddds, " "+d[:2]+" ") {
		return false
	}
	// Dez dígitos sem formatação costumam ser timestamps ou códigos.
	return len(d) == 11 || temPais || !semFormato
}

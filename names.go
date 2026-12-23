package anonimiza

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Names are found by reading the words of the text, since an expression with every
// known name would be slow and could not look at what comes before.

type token struct {
	start, end int
	plain      string // lower case, without accents
	upper      bool   // starts with a capital letter
}

var reToken = regexp.MustCompile(`[\p{L}\p{M}]+(?:['’\-][\p{L}\p{M}]+)*`)

// findNames returns the names in text[pos:limit] that need no word announcing them:
// a known first name followed by others, a known surname after a capitalized word, or
// a known first name alone after a word such as "com" or "obrigada".
func findNames(text string, pos, limit int, _ []finding) []finding {
	var words []token
	for _, m := range reToken.FindAllStringIndex(text[pos:limit], -1) {
		i, f := pos+m[0], pos+m[1]
		r, _ := utf8.DecodeRuneInString(text[i:])
		words = append(words, token{i, f, withoutAccents.Replace(strings.ToLower(text[i:f])), unicode.IsUpper(r)})
	}

	var found []finding
	for i := 0; i < len(words); i++ {
		if last := nameAt(text, words, i); last >= 0 {
			if isolated(text, words[i].start, words[last].end, isNameByte) {
				found = append(found, finding{Name, words[i].start, words[last].end})
			}
			i = last
		}
	}
	return found
}

func isNameByte(c byte) bool { return isAlnum(c) || c == '_' || c == '@' }

const maxNameWords = 8

// nameAt returns the last word of the name that starts at word i, or -1.
func nameAt(text string, words []token, i int) int {
	first := words[i]
	known := firstNames[first.plain]
	if !known && (!first.upper || first.end-first.start < 3 || placeWords[first.plain] || sentenceWords[first.plain] || notInNames[first.plain] ||
		nameConnectors[first.plain]) {
		return -1
	}
	// São Mateus, Dom Pedro and Colégio José are not people.
	if i > 0 && placeWords[words[i-1].plain] && words[i-1].upper && joined(text, words[i-1], first) {
		return -1
	}
	last, surname := i, false
	for j := i + 1; j < len(words) && j-i < maxNameWords; j++ {
		if !joined(text, words[j-1], words[j]) {
			break
		}
		w := words[j]
		if romanNumerals[text[w.start:w.end]] {
			if surnames[words[last].plain] {
				last = j // "José Oliveira II"
				break
			}
			return -1 // popes, kings and what is named after them
		}
		if nameConnectors[w.plain] {
			if w.plain == "e" && j+1 < len(words) && !surnames[words[j+1].plain] {
				break // "Ana Souza e Bruno Lima" are two people
			}
			continue // only counts if a name comes after it
		}
		if notInNames[w.plain] || !(surnames[w.plain] || firstNames[w.plain] || first.upper && w.upper) || !known && !w.upper {
			break
		}
		surname = surname || surnames[w.plain] || known && firstNames[w.plain]
		last = j
	}
	switch {
	case known && last > i && (surname || first.upper && !alsoWords[first.plain]):
		return last
	case !known && surname:
		return last
	case known && last == i && !ambiguousNames[first.plain] && !alsoWords[first.plain] && announced(text, words, i):
		return i
	}
	return -1
}

// joined reports whether only a few spaces separate two words.
func joined(text string, a, b token) bool {
	gap := text[a.end:b.start]
	return len(gap) <= 3 && strings.Trim(gap, " \t\u00a0") == ""
}

// announced reports whether the word before a first name shows that it is a person. A
// name in lower case needs a stronger one.
func announced(text string, words []token, i int) bool {
	if i == 0 {
		return false
	}
	before := words[i-1]
	gap := strings.TrimLeft(text[before.end:words[i].start], ".,!:\"'=")
	if len(gap) > 3 || strings.TrimSpace(gap) != "" {
		return false
	}
	if nameAnnouncers[before.plain] {
		return true
	}
	if !articles[before.plain] {
		return false
	}
	// "a Juliana" is enough, but in lower case it must be "com a juliana".
	return words[i].upper || i > 1 && joined(text, words[i-2], before) && nameAnnouncers[words[i-2].plain]
}

var (
	nameConnectors = set("de da do das dos e del di von van la")
	articles       = set("o a do da ao pelo pela")
	nameAnnouncers = set(`com para pra pro por sou chamo nome e senhor senhora sr sra dr dra dona seu cliente paciente titular
		responsavel usuario usuaria funcionario funcionaria aluno aluna motorista autor autora reu re testemunha
		medico medica oi ola obrigado obrigada valeu abs abraco abracos att atenciosamente cordialmente
		grato grata prezado prezada caro cara assinado colega gerente vendedor vendedora atendente`)
	// ambiguousNames are also places or words, so they need another name with them.
	ambiguousNames = set("vitoria vera lorena rosa gloria luz aurora flora marina francisco cruz socorro conceicao graca eva")
	// alsoWords are more often words than names, even with a capital letter.
	alsoWords = set("marco domingos tais aurora")

	romanNumerals = set("II III IV VI VII VIII IX XI XII XIII XIV XV XVI XXIII")
	// placeWords start names of places and institutions, not of people.
	placeWords = set(`rua avenida av praca travessa alameda estrada rodovia largo viela ponte viaduto banco hospital clinica
		laboratorio farmacia colegio escola creche igreja paroquia capela instituto fundacao associacao universidade
		faculdade shopping edificio condominio residencial parque estadio aeroporto estacao terminal cidade sao santa
		santo nossa dom rei lei grupo editora livraria padaria restaurante bar mercado supermercado loja empresa
		companhia cia rede casa vila jardim bairro rio porto estado municipio prefeitura camara tribunal ministerio
		secretaria governo diario sala auditorio fazenda sitio museu teatro cine premio copa taca torneio serra morro
		praia lagoa ilha barra campo campos costa universo projeto programa operacao linha metro estacao marco`)

	// sentenceWords have a capital letter only because they start a sentence.
	sentenceWords = set(`caso o a os as um uma no na nos nas em de da do ao com por para que se eu ele ela voce hoje ontem amanha segundo conforme`)

	// notInNames are capitalized words that often come next to a name without being
	// part of it.
	notInNames = set(`cpf cnpj rg cep cnh pis pix email e-mail telefone tel fone celular contato endereco nome data nascimento
		idade cidade estado bairro sexo profissao cargo status id codigo cliente paciente titular responsavel usuario
		senhor senhora sr sra dr dra rua avenida av pedido contrato nao sim presidente diretor diretora gerente fumaca`)

	// firstNames and surnames are common in Brazil, without accents.
	firstNames = set(`abel abigail ademar ademir adilson adriana adriano agatha agnaldo aida ailton alan alana alberto alcides
		alessandra alessandro alex alexandra alexandre alexsandro alfredo alice aline alisson allan alvaro amanda
		amelia ana analice anderson andre andrea andreia andressa angela angelica angelo anita antonia antonio aparecida
		arlete armando arnaldo arthur artur augusto barbara beatriz benedito benicio bernardo bianca breno bruna bruno
		caio camila camile carina carla carlos carmem carolina caroline catarina cauan caua cecilia celia celina celio
		celso cesar christian cicera cicero cintia clara clarice claudia claudio cleber cleide cleiton cleonice cristian
		cristiane cristiano cristina daiane dalva daniel daniela daniele danilo david davi debora deise denis denise
		denilson diana diego diogo dirce djalma domingos douglas edilson edmilson edna edson eduarda eduardo elaine elias
		eliana eliane elisa elisangela elizabeth eloa eloisa elza emanuel emanuelly emerson emilly enzo erica erick erika
		ester eunice evandro everton fabiana fabiano fabio fabricio fatima felipe fernanda fernando flavia flavio
		francisca francisco gabriel gabriela gabrielly genivaldo geovana geraldo geraldine gerson gilberto gilmar gilson
		giovana giovanna giovanni gisele gislaine glauber gloria graziela guilherme gustavo heitor helena helio heloisa
		henrique hugo humberto iara igor ines ingrid iolanda iracema irene isaac isabel isabela isabella isadora isaque
		israel ivan ivana ivone jackson jair jairo jaqueline janaina jandira jean jeferson jefferson jessica joana joao
		joaquim joaquina joel joelma jonas jonathan jorge jose josefa josiane josue joyce juan julia juliana juliano julio
		junior jurema jussara karen karina karine karla katia kaua kelly kevin laercio lais lara larissa laura leandro
		leila leonardo leonor leticia lidia ligia lilian lina lindalva livia lorena lorenzo louise lourdes lourival luan
		luana lucas lucia luciana luciano lucio lucimara ludmila luis luisa luiz luiza luzia magda maicon manoel manuel
		manuela mara marcela marcelo marcia marcio marco marcos margarida maria mariana marilene marilia marina mario
		marisa marlene marli marta mateus matheus mauricio mauro maximiliano mayara melissa michel michele miguel milena
		milton mirela miriam moacir moises monica murilo nadia nair natalia natasha nathalia neide neusa nelson nicolas
		nicole nilson nilton nina noemi olga olivia orlando osmar osvaldo oswaldo otavio pablo paloma pamela patricia
		paula paulo pedro pietra poliana priscila rafael rafaela raimunda raimundo ramon raquel raul rebeca regiane regina
		reginaldo reinaldo renan renata renato ricardo rita roberta roberto robson rodolfo rodrigo rogerio romulo ronaldo
		rosa rosana rosangela roseli rosemary rosilene rosimeire rubens rute sabrina samara samuel sandra sandro sara
		sarah sebastiana sebastiao sergio severino sheila sidnei silvana silvia silvio simone sofia solange sonia sophia
		stefany stella sueli suely suzana taina tais talita tamires tania tatiana tatiane teresa tereza terezinha thais
		thaissa thales thalita theo thiago tiago ubirajara valdemar valdir valentina valeria valter vanda vanderlei vanessa
		vania vera veronica vicente victor vilma vinicius vitor vitoria viviane wagner waldir wallace walter wanderley
		wanderson washington welington wellington wesley william willian wilson yago yara yasmin yuri zelia zilda`)
	surnames = set(`abreu aguiar albuquerque alencar almeida alves amaral amorim andrade antunes aragao araujo arruda assis azevedo
		bandeira barbosa barreto barros bastos batista bezerra bittencourt borges braga brandao brito bueno cabral caldas
		calixto camargo campos cardoso carneiro carvalho castro cavalcante cavalcanti cerqueira chagas chaves coelho
		conceicao cordeiro correa correia costa coutinho couto cruz cunha damasceno dantas dias domingues duarte dutra
		esteves evangelista fagundes falcao faria farias fernandes ferraz ferreira figueiredo fonseca fontes franca
		franco freire freitas furtado galvao garcia gomes goncalves gouveia graca gracas guedes guerra guimaraes gusmao
		henriques holanda jesus junqueira lacerda leal leao leite leme lemos lima lins lobato lobo lopes machado maciel
		magalhaes maia maranhao marinho marques martins matos mattos medeiros meireles melo mello mendes mendonca menezes
		mesquita miranda monteiro moraes morais moreira mota moura muniz nascimento neves nobrega nogueira novaes nunes
		oliveira pacheco padilha paiva parente passos pedrosa peixoto pena penha pereira peres pessoa pimenta pimentel
		pinheiro pinto pires pontes porto prado prates queiroz quintana ramos rangel rego reis resende rezende ribeiro
		rocha rodrigues sa salles sales sampaio santana santiago santos saraiva seixas serrano silva silveira simoes
		siqueira soares sousa souza tavares teixeira teles toledo torres trindade valente vargas vasconcelos veiga veloso
		viana vidal vieira vilela xavier zanetti`)
)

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
// a known first name, alone or followed by others, a known surname after a capitalized
// word, or any capitalized word in a greeting, as in "Oi, Kiyomi!". A first name alone
// needs a capital letter or a word such as "com" or "obrigada" before it.
func findNames(text string, pos, limit int, _ []finding) []finding {
	var words []token
	for _, m := range reToken.FindAllStringIndex(text[pos:limit], -1) {
		i, f := pos+m[0], pos+m[1]
		r, _ := utf8.DecodeRuneInString(text[i:])
		words = append(words, token{i, f, withoutAccents.Replace(strings.ToLower(text[i:f])), unicode.IsUpper(r)})
	}

	var found []finding
	for i := 0; i < len(words); i++ {
		last := nameAt(text, words, i)
		if last < 0 && greeted(text, words, i) {
			last = i
		}
		if last >= 0 {
			if isolated(text, words[i].start, words[last].end, isNameByte) {
				found = append(found, finding{Name, words[i].start, words[last].end})
			}
			i = last
		}
	}
	return found
}

// set2 is like set, for expressions with spaces.
func set2(expressions ...string) map[string]bool {
	c := map[string]bool{}
	for _, e := range expressions {
		c[e] = true
	}
	return c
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
	case known && last == i && loneName(text, words, i):
		return i
	}
	return -1
}

// loneName reports whether a known first name without a surname is a person.
func loneName(text string, words []token, i int) bool {
	first := words[i]
	if alsoWords[first.plain] {
		return false
	}
	if i+1 < len(words) && notPeople[first.plain+" "+words[i+1].plain] && joined(text, first, words[i+1]) {
		return false
	}
	if ambiguousNames[first.plain] {
		if !first.upper || i == 0 {
			return false
		}
		before := words[i-1]
		return greeted(text, words, i) ||
			articles[before.plain] && i > 1 && joined(text, before, first) && joined(text, words[i-2], before) && nameAnnouncers[words[i-2].plain]
	}
	if !first.upper {
		return announced(text, words, i)
	}
	// In lower case too, as in "bairro Helena".
	if i == 0 {
		return true
	}
	place := words[i-1].plain
	place = place[strings.LastIndexByte(place, '-')+1:] // "Porto Alegre-São Paulo"
	return !placeWords[place] || nameAnnouncers[place] || !joined(text, words[i-1], first)
}

// greeted reports whether a capitalized word is who a greeting is for: it comes after
// the greeting and a comma, and is followed by punctuation or the end of the line.
func greeted(text string, words []token, i int) bool {
	w := words[i]
	if i == 0 || !w.upper || w.end-w.start < 3 || notGreeted[w.plain] || notInNames[w.plain] || sentenceWords[w.plain] || placeWords[w.plain] {
		return false
	}
	before := words[i-1]
	greeting := greetings[before.plain] ||
		i > 1 && joined(text, words[i-2], before) && greetings[words[i-2].plain+" "+before.plain]
	if !greeting {
		return false
	}
	if gap := text[before.end:w.start]; len(gap) > 3 || strings.Trim(gap, " ") != "," {
		return false
	}
	return w.end == len(text) || strings.IndexByte("!,.\r\n", text[w.end]) >= 0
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
	// ambiguousNames are also places or words, so they need another name with them, or
	// something that is only said of people, as in "com a Marina".
	ambiguousNames = set(`vitoria vera lorena rosa gloria luz aurora flora marina francisco cruz socorro conceicao graca eva
		clara israel junior washington aparecida catarina jordan jordana virginia georgia mercedes celeste candida ida isa
		leia rosario hermes clemente roque amaro bento ramona ari estela dione adao noe nilton charles isis dalila oscar
		newton hamilton jackson wallace wagner luca adelaide salete regis roma sofia elvis linda neli altair regina gael
		olimpia felix serafim mariano otto ian`)
	// notPeople are expressions that start with a first name.
	notPeople = set2("maria fumaca", "maria mole", "ricardo eletro", "carlos drummond", "natalia beauty")

	greetings  = set2("oi", "ola", "bom dia", "boa tarde", "boa noite", "prezado", "prezada", "caro", "cara", "obrigado", "obrigada", "abs", "valeu")
	notGreeted = set(`pessoal gente galera equipe time turma todos todas tudo tudobem senhores senhoras amigo amiga amigos amigas
		colegas doutor doutora professor professora prof familia povo meu minha estou gostaria quero queria preciso segue
		aqui bom boa obrigado obrigada como sim nao qual quando onde quem mais muito favor clientes moderador admin suporte
		atendente vizinhos moradores condominos alunos pais mae pai filho filha amor querido querida`)
	// alsoWords are more often words than names, even with a capital letter.
	alsoWords = set("marco domingos tais aurora mercedes")

	romanNumerals = set("II III IV VI VII VIII IX XI XII XIII XIV XV XVI XXIII")
	// placeWords start names of places and institutions, not of people.
	placeWords = set(`rua avenida av praca travessa alameda estrada rodovia largo viela ponte viaduto banco hospital clinica
		laboratorio farmacia colegio escola creche igreja paroquia capela instituto fundacao associacao universidade
		faculdade shopping edificio condominio residencial parque estadio aeroporto estacao terminal cidade sao santa
		santo nossa dom rei san lei grupo editora livraria padaria restaurante bar mercado supermercado loja empresa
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
	firstNames = set(`abel abigail adailton adalberto adalgisa adao adelaide adelia adelina adelino adelmo ademar ademilson ademir
		aderbal adilson adolfo adriana adriano adrieli agatha agenor agnaldo agostinho aida ailton alan alana albertina
		alberto albino alcides aldair aldenora aldo alessandra alessandre alessandro alex alexandra alexandre alexia
		alexsandro alfredo alice aline alisson allan aloisio altair alvaro alvina alzira amanda amara amaro amelia
		amilton ana anabela analice analu ananda anderson andre andrea andreia andressa angela angelica angelo anisio
		anita antonella antonia antonio aparecida ari ariana ariane ariel arlete arlinda arlindo armando armindo arnaldo
		arthur artur astolfo augusto aurelio ayrton barbara beatriz belmiro benedita benedito benicio bento berenice
		bernadete bernadette bernardo betania betina beto bia bianca brenda breno brigida bruna bruno bryan cadu caio
		camila camile camille candida carina carla carlos carmelita carmem carolina caroline cassia cassiano cassio
		catarina catia caua cauan cecilia celeste celia celina celio celso cesar cesario charles christian cibele cicera
		cicero cida cintia cintya clara clarice clarissa claudemir claudete claudia claudinei claudio claudionor cleber
		cleide cleiton clelia clemente cleonice cleusa clodoaldo clovis conrado creuza cristian cristiane cristiano
		cristina cristovao dagoberto daiana daiane dalila dalva damaris damiana damiao dani daniel daniela daniele
		danilo danubia darci dario davi david davina debora deise deivid delfina denilson denis denise deolinda derci
		deyse diana diego dilma dilson dimas diogo dione dirce djair djalma domingos doralice dorival douglas duda dudu
		eder edgar edgard ediane edileuza edilson edinaldo edineia edite edith edivaldo edmilson edna edson eduarda
		eduardo edvaldo efigenia elaine elcio elena eleonora eliana eliane elias eliene eliete eliezer elio elis elisa
		elisangela eliseu elizabete elizabeth eloa eloi eloisa elton elvira elvis elza emanuel emanuela emanuele
		emanuelly emerson emilia emilly enrico enzo erasmo erica erick erika erivaldo ernani ernesto estela ester
		estevao euclides eugenia eugenio eulalia eunice euripedes eva evandro everaldo everton expedito ezequiel fabiana
		fabiano fabio fabiola fabricia fabricio fatima felicio felipe felix fernanda fernando fernao filipe filomena
		firmino flavia flaviana flaviano flavio floriano franciele francilene francisca francisco frederico gabi gabriel
		gabriela gabrielly gael genesio geni genilson genival genivaldo genoveva georgia geovana geralda geraldine
		geraldo gerardo germano gerson giane gilberto gilda gilmar gilson gilvan gioconda giovana giovanna giovanni
		gisela gisele gislaine gislene givaldo glauber glaucia glaucio gleice gloria goncalo graciela graziela gregorio
		greice guga guilherme gustavo guto hamilton haroldo heitor helder helen helena helio heloisa helton henrique
		henry herbert hercilia hermes hilario hilda hildebrando horacio hugo humberto iago ian iara iasmin idalina igor
		ilda ilma ilza inacia inacio ines ingrid iolanda iracema iraci iranildo irene irineu isa isaac isabel isabela
		isabella isadora isaias isaque isis ismael israel iuri ivan ivana ivanete ivanildo ivete ivo ivone izabel
		izadora jaciara jacira jackson jacqueline jadson jaime jair jairo jamil jamile janaina jandira janete janice
		jaqueline jarbas jean jeane jeferson jefferson jenifer jennifer jeremias jeronimo jessica joana joaninha joao
		joaquim joaquina jocelino joel joelma joice jonas jonatas jonathan jordana jorge jorgina josafa jose joseane
		josefa josefina joselia josiane josias josiel josimar josue jovelina joyce juan juarez juca jucelino judite
		judith julia juliana juliane juliano julieta juliete julio junior jurandir jurema jussara juvenal kaique kamila
		karen karina karine karla katia katiane kaua kauane keila kelly kevin kiara kiko laercio laiane laila lais lara
		larissa larisse laudelino laura lavinia laysa lazaro leandra leandro leda leia leidiane leila leo leonardo
		leonel leonidas leonor leopoldo leticia lia lidia lidiane liduina ligia lilia lilian liliana liliane lina
		lindalva lindaura lindinalva lineu livia livio lorena lorenzo lorraine louise lourdes lourenco lourival luan
		luana luca lucas lucia luciana luciano luciene lucimara lucio ludmila ludmilla luigi luis luisa luisinho luiz
		luiza lurdes lurdinha luzia luzinete magda maiara maicon maisa malu malvina manoel manu manuel manuela manuele
		mara marcela marcelino marcella marcelle marcelo marcia marcilio marcio marco marcone marcos margarida maria
		mariana mariangela mariano maribel mariele marilda marileide marilene marilia marilza marina marinalva marinete
		mario marisa mariza marlene marli marlon marluce marta martim martina mateus matheus matilde mauricio maurilio
		mauro maximiliano mayara maysa meire melina melissa mercedes micaela michel michele micheli miguel miguelina
		milena milton mirela miriam mirian miro moacir moises monica monique morgana murilo nadia nadir nair nanda nando
		natacha natalia natan natasha nathalia nathan neide neiva neli nelson nestor neusa neuza newton nicolas nicole
		nilson nilton nina nivaldo nivea noeli noemi norberto nubia odair odete odila olavo olegario olga olimpia olinto
		olivia onofre orestes orlando oscar osmar osmarina osni osorio osvaldo oswaldo otaviano otavio otilia otto pablo
		paloma pamela patricia patrick paula paulina pauline paulo pedro penelope petrucio pietra pietro plinio poliana
		pollyana polyana priscila priscilla querino quintino quiteria rafa rafael rafaela raiane raimunda raimundo
		raissa ramao ramiro ramon ramona raphael raquel raul rayane rayssa rebeca regiane regina reginaldo regis
		reinaldo renan renata renato ricardina ricardo rita roberta roberto robson rodolfo rodrigo rogerio romulo
		ronaldo ronan ronei roney roque rosa rosalia rosalina rosana rosane rosangela rosaria rosario roseli rosemary
		rosiane rosilene rosimeire rosineide ruan rubens rubia rui rute ruth ruy sabrina salete samanta samantha samara
		samira samuel sandra sandro sara sarah saulo savio sebastiana sebastiao selma serafim sergio severina severino
		sheila sidnei silas silmara silvana silvia silvina silvino silvio simao simone sirlei sirlene sofia solange
		sonia sophia soraia soraya stefany stella stephanie suelen sueli suellen suely susana suzana suzane taciana
		taina tainara tais taisa talita tamires tania tarcisio tarsila tassia tati tatiana tatiane tatiele teca telma
		teodoro terencio teresa teresinha tereza terezinha thaina thais thaissa thales thalia thalita thamires thaynara
		theo theodora theodoro thiago thomas thomaz tiago tobias tomas tomaz tonho ubirajara ulisses umberto valdecir
		valdelice valdemar valdemir valdenice valdete valdice valdinei valdir valdirene valdivino valentina valeria
		valmor valquiria valter vanda vandeir vanderlei vanessa vania vanusa vera verissimo veronica vicencia vicente
		victor vilma vilmar vilson vinicius virgilio virginia vitor vitoria vivi viviane vladimir wagner waldemar waldir
		wallace walmir walquiria walter wanda wanderley wanderson wanessa washington welington wellington wendel wesley
		william willian wilma wilmar wilson wladimir yago yara yasmim yasmin ygor yolanda yuri zacarias zeca zeferino
		zelia zelma zenaide zenilda zeze zilda zilma zoraide zuleica zuleide zulmira`)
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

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
		// In lower case too, a school or a street is not a person.
		if i > 0 && words[i].upper && publicPlaces[words[i-1].plain] && joined(text, words[i-1], words[i]) {
			i = wholeName(text, words, i)
			continue
		}
		last := nameAt(text, words, i)
		if last < 0 {
			last = greeted(text, words, i)
		}
		if last < 0 {
			last = introduced(text, words, i)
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
		if businessWords[w.plain] && w.upper {
			return -1 // "Mari Lanches"
		}
		if nameConnectors[w.plain] {
			if w.plain == "e" && j+1 < len(words) && !surnames[words[j+1].plain] {
				break // "Ana Souza e Bruno Lima" are two people
			}
			continue // only counts if a name comes after it
		}
		if notInNames[w.plain] || afterNames(w.plain) || !(surnames[w.plain] || firstNames[w.plain] || first.upper && w.upper) || !known && !w.upper {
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
		return greeted(text, words, i) >= 0 ||
			articles[before.plain] && i > 1 && joined(text, before, first) && joined(text, words[i-2], before) && nameAnnouncers[words[i-2].plain]
	}
	if !first.upper {
		return announced(text, words, i) || acts(text, words, i)
	}
	// In lower case too, as in "bairro Helena".
	if i == 0 {
		return true
	}
	place := words[i-1].plain
	place = place[strings.LastIndexByte(place, '-')+1:] // "Porto Alegre-São Paulo"
	return !placeWords[place] || nameAnnouncers[place] || !joined(text, words[i-1], first)
}

// acts reports whether the words after a name say what the person did, as in "me ligou".
func acts(text string, words []token, i int) bool {
	j := i + 1
	if j < len(words) && words[j].plain == "me" && joined(text, words[i], words[j]) {
		return true
	}
	if j+1 < len(words) && joined(text, words[i], words[j]) && pronouns[words[j].plain] {
		j++
	}
	return j < len(words) && joined(text, words[j-1], words[j]) && personVerbs[words[j].plain]
}

// greeted returns the last word of the name of who a greeting is for, or -1. It needs a
// capital letter and punctuation or the end of the line after it.
func greeted(text string, words []token, i int) int {
	if i == 0 || !mayBeName(words[i]) {
		return -1
	}
	before := words[i-1]
	if !greetings[before.plain] && !(i > 1 && joined(text, words[i-2], before) && greetings[words[i-2].plain+" "+before.plain]) {
		return -1
	}
	if gap := text[before.end:words[i].start]; len(gap) > 3 || strings.Trim(gap, " ") != "," && !joined(text, before, words[i]) {
		return -1
	}
	last := wholeName(text, words, i)
	if end := words[last].end; end < len(text) && strings.IndexByte("!,.?\r\n", text[end]) < 0 {
		return -1
	}
	return last
}

// introduced returns the last word of the name of who introduces themselves, as in
// "aqui é a Kiyomi", or -1.
func introduced(text string, words []token, i int) int {
	if i < 2 || !mayBeName(words[i]) || !articles[words[i-1].plain] || !joined(text, words[i-1], words[i]) || !joined(text, words[i-2], words[i-1]) {
		return -1
	}
	verb := words[i-2]
	if verb.plain == "sou" || verb.plain == "e" && i > 2 && joined(text, words[i-3], verb) && introductions[words[i-3].plain] {
		return wholeName(text, words, i)
	}
	return -1
}

// mayBeName rejects words that come where a name would, without being one.
func mayBeName(w token) bool {
	return w.upper && w.end-w.start >= 3 && !notGreeted[w.plain] && !notInNames[w.plain] && !sentenceWords[w.plain] &&
		!placeWords[w.plain] && !organizations[w.plain] && !alsoWords[w.plain] && !afterNames(w.plain)
}

// wholeName returns the last of the capitalized words that follow the first of a name.
func wholeName(text string, words []token, i int) int {
	last := i
	for j := i + 1; j < len(words) && j-i < maxNameWords && joined(text, words[j-1], words[j]); j++ {
		w := words[j]
		if nameConnectors[w.plain] && w.plain != "e" {
			continue
		}
		if !w.upper || notInNames[w.plain] || afterNames(w.plain) {
			break
		}
		last = j
	}
	return last
}

// afterNames reports whether a word follows a name without being part of it. This
// matters when every word has a capital letter, as in "CARLOS PAGOU O BOLETO".
func afterNames(plain string) bool {
	return personVerbs[plain] || pronouns[plain] || notSurnames[plain]
}

// repeatedNames finds again, with a capital letter, the first names of people found in
// the text, since only one of the mentions may have a word that announces it.
func repeatedNames(text string, accepted []finding) []finding {
	names := map[string]bool{}
	for _, f := range accepted {
		if f.kind != Name || !announcesPerson(text[:f.start]) {
			continue
		}
		value := text[f.start:f.end]
		m := reToken.FindString(value)
		plain := withoutAccents.Replace(strings.ToLower(m))
		// The others are found on their own.
		if (!firstNames[plain] || ambiguousNames[plain]) && mayBeName(token{0, len(m), plain, true}) {
			names[plain] = true
		}
	}
	if len(names) == 0 {
		return nil
	}
	var found []finding
	search := func(pos, limit int) {
		var words []token
		for _, m := range reToken.FindAllStringIndex(text[pos:limit], -1) {
			i, f := pos+m[0], pos+m[1]
			r, _ := utf8.DecodeRuneInString(text[i:])
			words = append(words, token{i, f, withoutAccents.Replace(strings.ToLower(text[i:f])), unicode.IsUpper(r)})
		}
		for i := 0; i < len(words); i++ {
			w := words[i]
			if !w.upper || !names[w.plain] || ambiguousNames[w.plain] && startsSentence(text, w.start) ||
				i > 0 && placeWords[words[i-1].plain] && !nameAnnouncers[words[i-1].plain] && joined(text, words[i-1], w) {
				continue
			}
			last := wholeName(text, words, i)
			if isolated(text, w.start, words[last].end, isNameByte) {
				found = append(found, finding{Name, w.start, words[last].end})
			}
			i = last
		}
	}
	pos := 0
	for _, f := range accepted {
		search(pos, f.start)
		pos = f.end
	}
	search(pos, len(text))
	return found
}

// rePersonBefore matches what is only said before the name of a person, unlike "nome",
// "responsável" and "com", which also come before things: a mistake with one of those
// would be repeated through the whole text.
var rePersonBefore = regexp.MustCompile(`(?i:(?:^|[^\p{L}])(?:sra?|dra?|dona|seu|senhora?|clientes?|pacientes?|alun[oa]|m[ée]dic[oa]|chamo|chama-se|` +
	`espos[oa]|marido|companheir[oa]|filh[oa]|irm[ãa]o?|m[ãa]e|sobrinh[oa]|net[oa]|cunhad[oa]|ti[oa]|av[óôo]|v[óôo]|prim[oa]|sogr[oa]|padrinho|madrinha|` +
	`vizinh[oa]|amig[oa]|namorad[oa]|noiv[oa]|oi|ol[áa]|bom dia|boa tarde|boa noite|parab[ée]ns|fala|obrigad[oa]|valeu|abs|prezad[oa]|car[oa]|` +
	`(?:sou|aqui [ée]|fala [ée]|com|para|pra) [oa]|nome(?: completo)?["']?[ ]?[:=])["'.,:=]{0,3}\s{0,3}["']?)$`)

func announcesPerson(before string) bool {
	return rePersonBefore.MatchString(before[max(0, len(before)-40):])
}

// startsSentence reports whether nothing comes before text[i:] in its sentence.
func startsSentence(text string, i int) bool {
	before := strings.TrimRight(text[:i], " \t")
	return before == "" || strings.IndexByte(".!?\r\n", before[len(before)-1]) >= 0
}

// joined reports whether only a few spaces separate two words, or the period of an
// initial, as in "Rosa M. Tavares".
func joined(text string, a, b token) bool {
	gap := text[a.end:b.start]
	if a.upper && a.end-a.start == 1 {
		gap = strings.TrimPrefix(gap, ".")
	}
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
		grato grata prezado prezada caro cara assinado colega gerente vendedor vendedora atendente
		tio tia avo vo primo prima sogro sogra padrinho madrinha vizinho vizinha amigo amiga namorado namorada noivo noiva
		irmao irma esposa marido filho filha`)
	pronouns = set("me te se nos lhe")
	// personVerbs say what someone did. Companies do these things too, so they are only
	// enough for a known first name.
	personVerbs = set(`ligou disse falou mandou chegou saiu pediu pagou caiu brigou avisou respondeu perguntou viajou faltou
		mudou veio trouxe levou esqueceu comprou vendeu assinou confirmou cancelou reclamou chorou dormiu acordou morreu nasceu casou`)
	// notSurnames also come after a name, but say nothing about it.
	notSurnames = set(`o a os as um uma ao em no na nos nas por para com sem que se ja nao vai vem foi esta estava ta tem tinha quer
		precisa pode deve liga ligue pague envie favor hoje ontem amanha agora urgente recebeu fez faz enviou solicitou solicita
		informou informa retornou aguarda aguardando compareceu realizou possui reside mora`)
	// publicPlaces are named after people.
	publicPlaces = set("colegio escola rua avenida praca estacao rodovia ponte aeroporto")
	// businessWords come after a name that is a brand.
	businessWords = set(`lanches delivery modas bolos doces eletro calcados veiculos imoveis cosmeticos store beauty burger pizzaria
		salgados festas moveis tintas motos pneus farma pet lanchonete grill`)
	// organizations are brands, teams and places that may be greeted or introduce themselves.
	organizations = set(`vivo claro oi tim nubank itau bradesco santander caixa inter picpay sicredi correios sedex uber ifood rappi amazon shopee
		magalu renner riachuelo netflix google microsoft apple samsung whatsapp instagram facebook telegram alexa siri unimed
		hapvida amil sabesp enel cemig copel detran inss sus serasa procon corinthians palmeiras flamengo vasco botafogo
		fluminense gremio internacional cruzeiro brasil portugal argentina mundo sampa recife salvador fortaleza natal belem manaus
		curitiba brasilia goiania maceio aracaju teresina cuiaba florianopolis paraiba pernambuco bahia ceara para acre deus jesus
		cristo papai mamae vovo vovo titio titia sindico sindica zelador porteiro motorista entregador tecnico coordenador
		coordenadora secretario secretaria recepcao financeiro vendas comercial cobranca marketing juridico rh ti sac bot robo
		assistente enfermeiro enfermeira engenheiro advogado advogada dono dona gerente supervisor supervisora chefe novo nova`)
	// ambiguousNames are also places or words, so they need another name with them, or
	// something that is only said of people, as in "com a Marina".
	ambiguousNames = set(`mari moema omar vitoria vera lorena rosa gloria luz aurora flora marina francisco cruz socorro conceicao graca eva
		clara israel junior washington aparecida catarina jordan jordana virginia georgia mercedes celeste candida ida isa
		leia rosario hermes clemente roque amaro bento ramona ari estela dione adao noe nilton charles isis dalila oscar
		newton hamilton jackson wallace wagner luca adelaide salete regis roma sofia elvis linda neli altair regina gael
		olimpia felix serafim mariano otto ian`)
	// notPeople are expressions that start with a first name.
	notPeople = set2("maria fumaca", "maria mole", "ricardo eletro", "carlos drummond", "natalia beauty")

	greetings     = set2("oi", "ola", "bom dia", "boa tarde", "boa noite", "prezado", "prezada", "caro", "cara", "obrigado", "obrigada", "abs", "valeu", "parabens", "fala", "e ai")
	introductions = set("aqui fala")
	notGreeted    = set(`pessoal gente galera equipe time turma todos todas tudo tudobem senhores senhoras amigo amiga amigos amigas
		colegas doutor doutora professor professora prof familia povo meu minha estou gostaria quero queria preciso segue
		aqui bom boa obrigado obrigada como sim nao qual quando onde quem mais muito favor clientes moderador admin suporte
		atendente atendimento vizinhos moradores condominos alunos pais mae pai filho filha amor querido querida`)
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
		agencia refinaria usina bacia construtora praia lagoa ilha barra campo campos costa universo projeto programa operacao linha metro estacao marco`)

	// sentenceWords have a capital letter only because they start a sentence.
	sentenceWords = set(`caso o a os as um uma no na nos nas em de da do ao com por para que se eu ele ela voce hoje ontem amanha segundo conforme
		esta este essa esse isto isso primeiro primeira segunda terceiro terceira quando onde como`)

	// notInNames are capitalized words that often come next to a name without being
	// part of it.
	notInNames = set(`cpf cnpj rg cep cnh pis pix email e-mail telefone tel fone celular contato endereco nome data nascimento
		idade cidade estado bairro sexo profissao cargo status id codigo cliente paciente titular responsavel usuario
		senhor senhora sr sra dr dra rua avenida av pedido contrato nao sim presidente diretor diretora gerente fumaca`)

	// firstNames and surnames are common in Brazil, without accents. Some of the first
	// names were seen in the ranking of IBGE, "Nomes no Brasil" (censo2022.ibge.gov.br/nomes).
	firstNames = set(`abdoulaye abel abigail adailton adalberto adalgisa adao adebayo adelaide adelia adelina adelino adelmo ademar
		ademilson ademir adenilson aderbal adilson adolfo adriana adriano adrieli agatha agenor agnaldo agostinho ahmed
		aida ailton akemi akira alan alana albertina alberto albino alcides aldair aldenora aldo alejandro alessandra
		alessandre alessandro alex alexandra alexandre alexia alexsandro alezinho alfredo alice aline alisson allan
		aloisio altair alvaro alvina alzira amanda amara amaro amelia amilton ana anabela analice analu ananda anderson
		andre andrea andreia andressa andrezinho angela angelica angelo aninha anisio anita antonella antonia antonio
		aparecida araci aracy ari ariana ariane ariel arlete arlinda arlindo armando armindo arnaldo arthur artur
		astolfo augusto aurelio ayrton barbara beatriz bebel belmiro benedita benedito benicio bento berenice bernadete
		bernadette bernardo betania betina beto bia bianca biazinha boris brenda breno brigida bruna brunao bruninha
		bruninho bruno bryan cadu caio camila camile camilinha camille camilo candida carina carla carlao carlinhos
		carlos carmelita carmem carolina caroline cassia cassiano cassio catarina catia caua cauan cauane cecilia
		celeste celia celina celio celso cesar cesario charles chica chico chidi chinedu christian cibele cicera cicero
		cida cintia cintya clara clarice clarissa claudemir claudenice claudete claudia claudinei claudinha claudio
		claudionor cleber cleide cleiton clelia clemente cleonice cleusa clodoaldo clovis conrado cosma cosme creuza
		cristian cristiane cristiano cristina cristovao dagoberto daiana daiane dalila dalva damaris damiana damiao dani
		daniel daniela daniele danilo danubia darci dario davi david davina debora deise deivid delfina denilson denis
		denise deolinda derci deusdete deyse diana diego dieguinho dilma dilson dimas dimitri diogo dione dirce djair
		djalma domingos doralice dorival douglas duda dudinha dudu edelson eder ederson edgar edgard ediane edicleia
		edileuza edilson edinaldo edineia edite edith edivaldo edmilson edna ednaldo edson eduarda eduardo edvaldo
		efigenia elaine elcio elena elenice eleonora eliana eliane elias eliene eliete eliezer elio elis elisa
		elisangela eliseu eliton elizabete elizabeth eloa eloi eloisa elton elvira elvis elza emanuel emanuela emanuele
		emanuelly emerson emiko emilia emilly emily enrico enzo erasmo erica erick erika erinaldo erivaldo erivan ernani
		ernesto esteban estefani estela ester estevao euclides eugenia eugenio eulalia eunice euripedes eva evandro
		everaldo everton expedita expedito ezequiel fabiana fabiano fabinha fabinho fabio fabiola fabricia fabricio
		fatima fatou fefe felicio felipe felipinho felix fernanda fernandinha fernando fernao filipe filomena firmino
		flavia flaviana flaviano flavinha flavio floriano franciele francilene francinete francisca francisco frederico
		gabi gabizinha gabriel gabriela gabriele gabrielly gael genesio geni genilda genilson genilton genival genivaldo
		genoveva georgia geovana geralda geraldine geraldo gerardo germano gerson giane gilberto gilda gildasio gilmar
		gilson gilvan gioconda giovana giovanna giovanni gisela gisele gislaine gislene giuseppe givaldo glauber glaucia
		glaucio gleice gleidson gleison gloria goncalo graciela graziela gregorio greice guga gugu gui guilherme gunther
		gustavo guto hamilton hans haroldo harumi hassan heidi heinrich heitor helder helen helena helga helio hellen
		heloisa heloise helton henrique henry herbert hercilia hermes hilario hilda hildebrando hiroshi horacio hudson
		hugo humberto iago ian iara iasmin ibrahim icaro idalina igor ilda ilma ilza inacia inacio inae ines ingrid
		ingryd iolanda iracema iraci iranildo irene irineu isa isaac isabel isabela isabella isadora isaias isaque
		isinha isis ismael israel italo iuri ivan ivana ivaneide ivanete ivanilda ivanildo ivete ivo ivone izabel
		izadora jaciara jacira jackson jacqueline jadson jaime jair jairo jamal jamil jamile jamily janailton janaina
		jandira janete janice jaqueline jarbas javier jean jeane jeferson jefferson jenifer jennifer jeremias jeronimo
		jessica jesualdo jhon jhonata jhonatan jhonny joana joaninha joao joaozinho joaquim joaquina joca jocelino joel
		joelma johnny joice jonas jonatas jonathan jordana jorge jorgina josafa jose joseane josefa josefina joselia
		josenildo josiane josias josiel josilene josimar josineide josivaldo josivan josue jovelina joyce juan juarez
		juca jucelia jucelino judite judith juju julia juliana juliane juliano julieta juliete julinha julinho julio
		juninho junior jurandir jurema jussara juvenal kaiky kaique kaka kamila kaori karen karina karine karla katia
		katiane kaua kauan kauane kaue kawan kayky kazuo keila keka kelly kenji kenzo kethellyn ketlyn kevin khalil
		kiara kiko kiyomi klaus kwame laercio laiane laila lais lara lari larinha larissa larisse lauane laudelino laura
		lavinia laysa lazaro leandra leandro leda leia leidiane leila lele leo leonardo leonel leonidas leonor leopoldo
		leozinho leticia leticinha lia lidia lidiane liduina ligia lilia lilian liliana liliane lina lindalva lindaura
		lindinalva lineu lipe livia livio lorena lorenzo lorraine lorrana louise lourdes lourdinha lourenco lourival
		luan luana luca lucas lucia luciana luciane luciano luciene lucilene lucimar lucimara lucineide lucio ludmila
		ludmilla luigi luis luisa luisinho luiz luiza luizinho lurdes lurdinha luzia luzinete magda maiara maicol maicon
		maikel maisa malu malvina mamadou manoel manu manuel manuela manuele mara marcao marcela marcelino marcella
		marcelle marcelo marcia marcilio marcinha marcinho marcio marco marcone marcos maressa margarida mari maria
		mariana mariangela mariano mariazinha maribel mariele mariinha marilda marileide marilene marilia marilza marina
		marinalva marineide marinete marinez mario marisa mariza marlene marli marlon marluce marquinhos marta martim
		martina mateus mateuzinho matheus matheuzinho matilde mauricio maurilio mauro maximiliano mayara maykon maysa
		mayumi meire melina melissa mercedes mercedita micaela micaele michael michel michele micheli michelly midori
		miguel miguelina miguelito mikaela milena milton mirela miriam mirian miro mirtes moacir moema mohamed mohammed
		moises monica monique morgana murilo mustafa nabil nadia nadim nadir naiara nair nanda nando naomi natacha
		natalia natan natasha nathalia nathaly nathan nayara neide neidinha neiva neli nelson nestor neusa neuza newton
		ngozi nicolas nicole nicoly nilda nildo nilson nilton nilza nina nininha nivaldo nivea noeli noemi norberto
		nubia odair odete odila olavo olegario olga olimpia olinto olivia omar onofre orestes orlando oscar osmar
		osmarina osni osorio osvaldo oswaldo otaviano otavio otilia otto ousmane pablo paloma pamela patricia patricinha
		patrick paula paulina pauline paulinha paulinho paulo pedrinho pedro penelope petrucio pietra pietro plinio
		poliana pollyana polyana potira priscila priscilla querino quintino quiteria rafa rafael rafaela rafinha raiane
		raimunda raimundinha raimundo raira raissa ramao ramiro ramon ramona raoni raphael raquel raul rayane rayanne
		rayssa rebeca regiane regina reginaldo regininha regis reinaldo renan renata renatinha renatinho renato rhuan
		ricardina ricardinho ricardo richard rita robert roberta robertinho roberto robson rodolfo rodrigao rodrigo
		rogerio romulo ronald ronaldo ronan ronei roney roque rosa rosalia rosalina rosana rosane rosangela rosaria
		rosario roseli rosemary rosemeire rosiane rosicleide rosilane rosilda rosilene rosimar rosimeire rosinaldo
		rosineide rosinete ruan rubens rubia rui rute ruth ruy ryan sabrina salete salvatore samanta samantha samara
		samia samir samira samuel sandra sandrinha sandro sara sarah satoshi saulo savio sayuri sebastiana sebastiao
		selma serafim serginho sergio severina severino sheila sidnei silas silmara silvana silvia silvina silvino
		silvio simao simone sirlei sirlene sofia solange sonia sophia soraia soraya stefany stella stephanie stephany
		sthefany suelen sueli suellen suely susana suzana suzane taciana taina tainah tainara tais taisa takashi talita
		tamires tania tarcisio tarsila tassia tati tatiana tatiane tatiele tayna teca telma teodoro terencio teresa
		teresinha tereza terezinha thaina thais thaissa thales thalia thalita thamires thayna thaynara theo theodora
		theodoro theus thiago thiaguinho thomas thomaz tiago tiao tito tobias tomas tomaz tomoko tonho tonico toninho
		uanderson ubirajara ubiratan uelinton uesley uilson ulisses umberto vagner valdeci valdecir valdelice valdemar
		valdemir valdenice valdenir valdete valdice valdinei valdir valdirene valdivino valentina valeria valesca valmir
		valmor valquiria valter vanda vandeir vanderlei vanderson vandinha vanessa vania vaninha vanusa vera verissimo
		veronica vicencia vicente victor vilma vilmar vilson vini vinicius virgilio virginia vitinho vitor vitoria
		vitorio vivi viviane vladimir wagner waldemar waldir wallace wallison walmir walquiria walter wanda wanderleia
		wanderley wanderson wanessa washington welington wellington welton wendel wendell wesley wesleyzinho weverton
		william willian wilma wilmar wilson wladimir xande ximena yago yan yara yasmim yasmin yasmine yasser yeison ygor
		yohana yoko yolanda youssef yuki yuri zacarias zaid ze zeca zeferino zefinha zelia zelma zenaide zenilda zeze
		zezinho zilda zilma zoraide zuleica zuleida zuleide zuleika zulmira`)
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

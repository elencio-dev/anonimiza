// Package anonimiza troca dados pessoais brasileiros por marcadores
// reversíveis, sem acessar a rede.
//
//	seguro, sessao := anonimiza.Anonimizar("CPF 529.982.247-25")
//	// seguro == "CPF [CPF_1]"
//	original := sessao.Reverter(seguro)
//
// Por padrão, a detecção usa formatos e dígitos verificadores. ComContexto
// procura também nomes e endereços, e ComChave troca os marcadores numerados por
// pseudônimos iguais entre sessões. O pacote protecao aplica tudo isso a um
// cliente HTTP.
//
// A detecção reduz o risco de
// vazamento, mas não garante a remoção de todos os dados pessoais.
package anonimiza

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// Tipo identifica a categoria de um dado pessoal.
type Tipo string

const (
	CPF      Tipo = "CPF"
	CNPJ     Tipo = "CNPJ"
	Email    Tipo = "EMAIL"
	Telefone Tipo = "TELEFONE"
	// Pix é a chave Pix aleatória (UUID v4). As demais chaves Pix são
	// detectadas como CPF, CNPJ, Email ou Telefone.
	Pix Tipo = "PIX"

	// Os tipos abaixo só são detectados com ComContexto.
	Nome       Tipo = "NOME"
	Cidade     Tipo = "CIDADE"
	Endereco   Tipo = "ENDERECO"
	CEP        Tipo = "CEP"
	RG         Tipo = "RG"
	Nascimento Tipo = "NASCIMENTO"
	Cartao     Tipo = "CARTAO"
)

// Marcadores têm a forma [TIPO_N], em que TIPO usa apenas letras de A a Z e N é
// um número ou, nos pseudônimos, um código hexadecimal.
// reMarcador reconhece só a forma: quem decide se um marcador pertence à sessão
// é valores.porMarcador.
const formatoMarcador = "[%s_%d]"

var reMarcador = regexp.MustCompile(`\[[A-Z]+_[0-9A-F]+\]`)

// Sessao guarda, somente em memória, a relação entre marcadores e valores.
// Use a mesma sessão em uma conversa para que um valor repetido receba sempre
// o mesmo marcador. É segura para uso concorrente.
type Sessao struct {
	mu          sync.RWMutex
	ignorados   map[Tipo]bool
	contexto    bool
	chave       Chave // vazia nas sessões com marcadores numerados
	semReversao bool
	// guardados é uma função porque fmt não chama Format em cópias nem em campos
	// não exportados, mas também não mostra o que uma função captura.
	guardados func() *valores
	ultimo    map[Tipo]int
	total     map[Tipo]int
}

type valores struct {
	porValor    map[dado]string
	porMarcador map[string]string // valor vazio: conhecido, mas não guardado
}

func semValores() func() *valores {
	v := &valores{map[dado]string{}, map[string]string{}}
	return func() *valores { return v }
}

type dado struct {
	tipo  Tipo
	valor string
}

// Opcao configura uma Sessao.
type Opcao func(*Sessao)

// Ignorar desliga a detecção dos tipos informados. Ignorar(Pix) é útil em logs
// que usam UUID v4 como identificador de requisição.
func Ignorar(tipos ...Tipo) Opcao {
	return func(s *Sessao) {
		for _, t := range tipos {
			s.ignorados[t] = true
		}
	}
}

// NovaSessao cria uma sessão vazia.
func NovaSessao(opcoes ...Opcao) *Sessao {
	s := &Sessao{
		ignorados: map[Tipo]bool{},
		guardados: semValores(),
		ultimo:    map[Tipo]int{},
		total:     map[Tipo]int{},
	}
	for _, o := range opcoes {
		o(s)
	}
	if s.semReversao && s.chave.segredo == nil {
		panic("anonimiza: SemReversao exige ComChave")
	}
	return s
}

// Anonimizar processa um texto em uma sessão nova.
func Anonimizar(texto string, opcoes ...Opcao) (string, *Sessao) {
	s := NovaSessao(opcoes...)
	return s.Anonimizar(texto), s
}

// Anonimizar troca os dados detectados por marcadores como [CPF_1].
func (s *Sessao) Anonimizar(texto string) string {
	// As opções não mudam depois de NovaSessao, então a detecção, que é a parte
	// demorada, dispensa a trava.
	achados := detectar(texto, s.ignorados, s.contexto)
	if len(achados) == 0 {
		return texto
	}

	// Marcadores já escritos no texto não podem ser reutilizados.
	reservados := map[string]bool{}
	for _, m := range reMarcador.FindAllString(texto, -1) {
		reservados[m] = true
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var b strings.Builder
	b.Grow(len(texto))
	pos := 0
	for _, a := range achados {
		b.WriteString(texto[pos:a.inicio])
		b.WriteString(s.marcador(a.tipo, texto[a.inicio:a.fim], reservados))
		pos = a.fim
	}
	b.WriteString(texto[pos:])
	return b.String()
}

func (s *Sessao) marcador(t Tipo, valor string, reservados map[string]bool) string {
	if s.chave.segredo != nil {
		return s.pseudonimo(t, valor)
	}
	v := s.guardados()
	k := dado{t, valor}
	if m, ok := v.porValor[k]; ok {
		return m
	}
	for {
		s.ultimo[t]++
		m := fmt.Sprintf(formatoMarcador, t, s.ultimo[t])
		if reservados[m] {
			continue
		}
		// strings.Clone evita manter o texto inteiro vivo na memória.
		k.valor = strings.Clone(valor)
		v.porValor[k] = m
		v.porMarcador[m] = k.valor
		s.total[t]++
		return m
	}
}

func (s *Sessao) pseudonimo(t Tipo, valor string) string {
	m := s.chave.pseudonimo(t, valor)
	v := s.guardados()
	if _, ok := v.porMarcador[m]; !ok {
		if s.semReversao {
			valor = ""
		}
		v.porMarcador[m] = strings.Clone(valor)
		s.total[t]++
	}
	return m
}

// Reverter troca os marcadores desta sessão pelos valores originais.
// Marcadores desconhecidos permanecem como estão.
func (s *Sessao) Reverter(texto string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.guardados == nil { // Sessao que não veio de NovaSessao
		return texto
	}
	v := s.guardados()
	return reMarcador.ReplaceAllStringFunc(texto, func(m string) string {
		if valor := v.porMarcador[m]; valor != "" {
			return valor
		}
		return m
	})
}

// reMarcadorAlterado aceita as mudanças que modelos de IA costumam fazer:
// minúsculas, espaço no lugar de "_" e barras de Markdown.
var reMarcadorAlterado = regexp.MustCompile(`\\?\[ ?([A-Za-z]{2,12})(?:\\?_|[ \-])([0-9A-Fa-f]{1,16}) ?\\?\]`)

// ReverterResposta é como Reverter, mas também reconhece marcadores levemente
// alterados, como [cpf 1] e \[CPF\_1\]. Use em textos escritos por uma IA.
func (s *Sessao) ReverterResposta(texto string) string {
	return reMarcadorAlterado.ReplaceAllStringFunc(texto, func(m string) string {
		p := reMarcadorAlterado.FindStringSubmatch(m)
		original := "[" + strings.ToUpper(p[1]+"_"+p[2]) + "]"
		if valor := s.Reverter(original); valor != original {
			return valor
		}
		return m
	})
}

// Contagem informa quantos valores distintos de cada tipo foram encontrados.
func (s *Sessao) Contagem() map[Tipo]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c := make(map[Tipo]int, len(s.total))
	for t, n := range s.total {
		c[t] = n
	}
	return c
}

// Descartar faz a sessão esquecer os valores originais. Marcadores já emitidos
// deixam de ser reversíveis e não são reutilizados. A sessão continua utilizável.
//
// A memória é liberada pelo coletor de lixo, sem ser sobrescrita.
func (s *Sessao) Descartar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.guardados = semValores()
	s.total = map[Tipo]int{}
}

// Format impede que os valores originais apareçam em logs com o pacote fmt.
func (s *Sessao) Format(f fmt.State, _ rune) {
	if s == nil {
		fmt.Fprint(f, "anonimiza.Sessao(nil)")
		return
	}
	fmt.Fprintf(f, "anonimiza.Sessao%v", s.Contagem())
}

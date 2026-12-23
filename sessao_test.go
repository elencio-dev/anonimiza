package anonimiza

import (
	"fmt"
	"sync"
	"testing"
)

func TestDescartarEsqueceOsValores(t *testing.T) {
	s := NovaSessao()
	seguro := s.Anonimizar("ana@x.com")
	s.Descartar()
	if got := s.Reverter(seguro); got != "[EMAIL_1]" {
		t.Errorf("valor ainda reversível depois do descarte: %q", got)
	}
	if n := len(s.Contagem()); n != 0 {
		t.Errorf("contagem com %d tipos depois do descarte", n)
	}
}

func TestDescartarNaoReutilizaMarcadores(t *testing.T) {
	s := NovaSessao()
	s.Anonimizar("ana@x.com")
	s.Descartar()
	if got := s.Anonimizar("bia@x.com"); got != "[EMAIL_2]" {
		t.Errorf("obteve %q; um marcador antigo passaria a indicar outra pessoa", got)
	}
}

func TestDescartarDuranteUso(t *testing.T) {
	s := NovaSessao()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			s.Reverter(s.Anonimizar(fmt.Sprintf("u%d@x.com", i)))
		}(i)
		go func() {
			defer wg.Done()
			s.Descartar()
		}()
	}
	wg.Wait()
}

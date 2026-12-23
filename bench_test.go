package anonimiza

import (
	"fmt"
	"strings"
	"testing"
)

const benchmarkText = "O cliente João da Silva, CPF 529.982.247-25, reside na Rua das Flores, 123, em Campinas/SP. " +
	"O contrato foi assinado ontem e a entrega ficou combinada para a próxima semana. Contato: ana@exemplo.com.br. "

func BenchmarkAnonymize(b *testing.B) {
	for _, c := range []struct {
		name    string
		options []Option
	}{{"default", nil}, {"context", []Option{WithContextDetection()}}} {
		for _, kb := range []int{1, 64} {
			text := strings.Repeat(benchmarkText, kb*1024/len(benchmarkText)+1)
			b.Run(fmt.Sprintf("%s/%dKB", c.name, kb), func(b *testing.B) {
				b.SetBytes(int64(len(text)))
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					Anonymize(text, c.options...)
				}
			})
		}
	}
}

func BenchmarkRestoreResponse(b *testing.B) {
	safe, s := Anonymize(strings.Repeat(benchmarkText, 320))
	b.SetBytes(int64(len(safe)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s.RestoreResponse(safe)
	}
}

func BenchmarkStream(b *testing.B) {
	s := NewSession()
	s.Anonymize(benchmarkText)
	b.ReportAllocs()
	st := s.Stream()
	for i := 0; i < b.N; i++ { // one token
		st.Write(" [CPF_1]")
	}
}

package protecao_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/seu-usuario/anonimiza/protecao"
)

func ExampleTransporte() {
	ia := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		fmt.Println("a IA recebe:", string(b))
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"resposta":"Escreva para [EMAIL_1]."}`)
	}))
	defer ia.Close()

	cliente := &http.Client{Transport: &protecao.Transporte{}}
	resp, err := cliente.Post(ia.URL, "application/json", strings.NewReader(`{"pergunta":"Como falo com ana@x.com?"}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println("você recebe:", string(b))
	// Output:
	// a IA recebe: {"pergunta":"Como falo com [EMAIL_1]?"}
	// você recebe: {"resposta":"Escreva para ana@x.com."}
}

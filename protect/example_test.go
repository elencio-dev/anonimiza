package protect_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/elencio-dev/anonimiza/protect"
)

func ExampleTransport() {
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		fmt.Println("the AI gets:", string(b))
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"resposta":"Escreva para [EMAIL_1]."}`)
	}))
	defer ai.Close()

	client := &http.Client{Transport: &protect.Transport{}}
	resp, err := client.Post(ai.URL, "application/json", strings.NewReader(`{"pergunta":"Como falo com ana@x.com?"}`))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println("you get:", string(b))
	// Output:
	// the AI gets: {"pergunta":"Como falo com [EMAIL_1]?"}
	// you get: {"resposta":"Escreva para ana@x.com."}
}

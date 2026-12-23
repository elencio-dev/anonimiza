// Command webapp is a web application that asks an AI on behalf of its users, each one
// with a separate session. The AI here is a fake one, that shows what it received:
//
//	go run ./examples/webapp
//	curl -H 'X-User: ana' -d 'Sou a cliente Ana Souza, CPF 529.982.247-25' localhost:8080
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/protect"
)

func main() {
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		fmt.Printf("the AI received: %s\n", b)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Você disse: %s\n", b)
	}))
	defer ai.Close()

	store := anonimiza.NewStore(30*time.Minute, anonimiza.WithContextDetection())
	client := &http.Client{Transport: &protect.Transport{MaxBytes: 1 << 20}, Timeout: time.Minute}

	ask := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, ai.URL, http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		req.Header.Set("Content-Type", "text/plain; charset=utf-8")
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "the AI did not answer", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.Copy(w, resp.Body)
	})

	// In a real application, the user comes from the login, and never from a header
	// that anyone can write.
	user := func(r *http.Request) string { return r.Header.Get("X-User") }
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: protect.Middleware(store, user)(ask), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

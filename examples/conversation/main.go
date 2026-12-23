// Command conversation talks to an AI without giving it any personal data. By default
// it uses a local Ollama:
//
//	go run ./examples/conversation -model gemma3
//	OPENAI_API_KEY=... go run ./examples/conversation -provider openai -model <model>
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/protect"
	"github.com/elencio-dev/anonimiza/protect/providers"
)

func main() {
	log.SetFlags(0)
	name := flag.String("provider", "ollama", "ollama, openai, anthropic or gemini")
	model := flag.String("model", "", "name of the model")
	flag.Parse()

	var provider providers.Provider
	switch *name {
	case "ollama":
		provider = providers.Ollama("")
	case "openai":
		provider = providers.OpenAI(os.Getenv("OPENAI_API_KEY"), "")
	case "anthropic":
		provider = providers.Anthropic(os.Getenv("ANTHROPIC_API_KEY"), "")
	case "gemini":
		provider = providers.Gemini(os.Getenv("GEMINI_API_KEY"), "")
	default:
		log.Fatal("unknown provider")
	}
	if *model == "" {
		log.Fatal("give the name of the model with -model")
	}

	client := providers.Client{Provider: provider, Transport: &protect.Transport{
		Audit: func(e protect.Event) { fmt.Println("  replaced so far:", e.Counts) },
		Base:  http.DefaultTransport,
	}}
	session := anonimiza.NewSession(anonimiza.WithContextDetection())
	defer session.Discard()
	ctx := protect.WithSession(context.Background(), session)
	q := providers.Request{Model: *model,
		System: "Responda em português. Textos como [NOME_1] substituem dados: copie-os exatamente como estão."}

	fmt.Print("> ")
	for in := bufio.NewScanner(os.Stdin); in.Scan(); fmt.Print("> ") {
		q.Messages = append(q.Messages, providers.Message{Role: providers.User, Text: in.Text()})
		answer, err := client.Send(ctx, q)
		if err != nil {
			log.Fatal(err)
		}
		q.Messages = append(q.Messages, providers.Message{Role: providers.Assistant, Text: answer.Text})
		fmt.Println(answer.Text)
	}
}

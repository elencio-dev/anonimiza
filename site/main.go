//go:build js && wasm

// Command site runs the library in the browser, for the demo on the website.
package main

import (
	"syscall/js"

	"github.com/elencio-dev/anonimiza"
)

// anonymize(text, context) returns [safe text, number of values found]. Each
// call uses a new session, so the page keeps no data.
func anonymize(_ js.Value, args []js.Value) any {
	var options []anonimiza.Option
	if args[1].Bool() {
		options = append(options, anonimiza.WithContextDetection())
	}
	safe, session := anonimiza.Anonymize(args[0].String(), options...)
	defer session.Discard()
	found := 0
	for _, n := range session.Counts() {
		found += n
	}
	return []any{safe, found}
}

func main() {
	js.Global().Set("anonymize", js.FuncOf(anonymize))
	js.Global().Get("document").Call("dispatchEvent", js.Global().Get("Event").New("anonimiza-ready"))
	select {}
}

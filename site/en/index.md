---
title: Home
hide: [toc]
demo: true
---

# Remove Brazilian personal data before text reaches an AI

A Go library, with a local proxy for other languages, that swaps CPF, e-mail, phone and other data for markers, then puts the originals back in the response. It works offline, but [does not find everything](limitations.md).

Try it: your text stays in this browser.

<div class="demo" id="demo" role="group" aria-label="Demo" data-loading="Loading the demo (about 1 MB)…" data-none="Nothing found." data-one="1 value replaced." data-many="{n} values replaced." data-check="Read the result: detection misses some data." data-off="Names, addresses, cards and other kinds were not looked for." data-copied="Protected text copied" data-select="Could not copy. The text is selected: use your keyboard to copy it." data-error="The demo did not load. The text shown is an example; reload the page to try again.">
  <div class="pane">
    <div class="bar"><label for="input">Original text, in Portuguese</label><button id="reset" type="button" disabled>Reset</button></div>
    <textarea id="input" lang="pt-BR" spellcheck="false" autocomplete="off" readonly>Cliente Zuleica Prado, CPF 529.982.247-25, mora em Campinas.

E-mail zuleica@exemplo.com.br, telefone (11) 98765-4321.</textarea>
  </div>
  <div class="pane">
    <div class="bar"><span id="outlabel">Protected text</span><button id="copy" type="button" disabled>Copy</button></div>
    <output id="output" for="input context" aria-labelledby="outlabel" aria-live="off" lang="pt-BR">Cliente <mark>[NOME_1]</mark>, CPF <mark>[CPF_1]</mark>, mora em <mark>[CIDADE_1]</mark>.

E-mail <mark>[EMAIL_1]</mark>, telefone <mark>[TELEFONE_1]</mark>.</output>
  </div>
  <div class="foot">
    <label class="check"><input id="context" type="checkbox" checked disabled> Also look for names, cities, addresses and other data (makes more mistakes)</label>
    <p id="status" role="status" aria-atomic="true"></p>
  </div>
</div>

In the library and the commands, this option is off by default: turn it on with `WithContextDetection()` or `-context`.

[Get started](install.md){ .md-button .md-button--primary }
[See the AI layer](ai-layer.md){ .md-button }

## The answer comes back complete

```go
safe, session := anonimiza.Anonymize("Is CPF 529.982.247-25 valid?")
// Is CPF [CPF_1] valid?

response := callAI(safe) // CPF [CPF_1] is valid.
fmt.Println(session.RestoreResponse(response))
// CPF 529.982.247-25 is valid.
```

The session keeps the original values in memory. Package [`protect`](ai-layer.md) does all of this on its own for any Go HTTP client.

!!! warning "Before using it with real data"

    Detection does not find everything: evaluate it with your own texts and read the [limitations](limitations.md). Until v1.0.0, the API may change between versions.

## Where to go next

- [What it detects](detection.md), by default and with context detection
- [Conversations](conversations.md): the same markers across messages
- [Pseudonyms](pseudonyms.md): the same marker for the same person, for logs
- [Other languages and agents](proxy.md): a local proxy, for programs that are not in Go
- [Threats and protections](security.md): what is protected and what remains with you
- [Accuracy](accuracy.md): how much it finds, and how that was measured

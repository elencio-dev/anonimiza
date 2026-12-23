---
title: Início
hide: [toc]
demo: true
---

# Tire os dados pessoais antes que o&nbsp;texto&nbsp;chegue&nbsp;à&nbsp;IA

Uma biblioteca Go que troca CPF, e-mail, telefone e outros dados por marcadores e depois recoloca os originais na resposta. Funciona offline e não tem dependências.

<div class="demo" id="demo" role="group" aria-label="Demonstração" data-loading="Carregando a demonstração (cerca de 1 MB)…" data-none="Nenhum dado pessoal encontrado" data-one="1 dado trocado" data-many="{n} dados trocados" data-copied="Texto protegido copiado" data-select="Não foi possível copiar. O texto está selecionado: copie pelo teclado." data-error="A demonstração não carregou. O texto exibido é um exemplo; recarregue a página para tentar de novo.">
  <div class="pane">
    <div class="bar"><label for="input">Texto original</label><button id="reset" type="button" disabled>Restaurar exemplo</button></div>
    <textarea id="input" lang="pt-BR" spellcheck="false" autocomplete="off" readonly>Cliente Zuleica Prado, CPF 529.982.247-25, mora em Campinas.

E-mail zuleica@exemplo.com.br, telefone (11) 98765-4321.</textarea>
  </div>
  <div class="pane">
    <div class="bar"><span id="outlabel">Texto protegido</span><button id="copy" type="button" disabled>Copiar</button></div>
    <output id="output" for="input context" aria-labelledby="outlabel" aria-live="off" lang="pt-BR">Cliente <mark>[NOME_1]</mark>, CPF <mark>[CPF_1]</mark>, mora em <mark>[CIDADE_1]</mark>.

E-mail <mark>[EMAIL_1]</mark>, telefone <mark>[TELEFONE_1]</mark>.</output>
  </div>
  <div class="foot">
    <label class="check"><input id="context" type="checkbox" checked disabled> Procurar também nomes, cidades, endereços e outros dados (erra mais)</label>
    <p id="status" role="status" aria-atomic="true"></p>
  </div>
</div>

Tudo roda no seu navegador. O texto que você digita não é enviado a lugar nenhum.

[Começar](install.md){ .md-button .md-button--primary }
[Ver a camada para IA](ai-layer.md){ .md-button }

## A resposta volta completa

```go
safe, session := anonimiza.Anonymize("O CPF 529.982.247-25 é válido?")
// O CPF [CPF_1] é válido?

response := callAI(safe) // O CPF [CPF_1] é válido.
fmt.Println(session.RestoreResponse(response))
// O CPF 529.982.247-25 é válido.
```

A sessão guarda os valores originais na memória. O pacote [`protect`](ai-layer.md) faz tudo isso sozinho em qualquer cliente HTTP em Go.

!!! warning "Antes de usar com dados reais"

    A detecção não encontra tudo: avalie com textos seus e leia as [limitações](limitations.md). Até a v1.0.0, a API pode mudar entre versões.

## Por onde seguir

- [O que detecta](detection.md), por padrão e com detecção por contexto
- [Conversas](conversations.md): os mesmos marcadores entre mensagens
- [Pseudônimos](pseudonyms.md): o mesmo marcador para a mesma pessoa, em logs
- [Outras linguagens e agentes](proxy.md): um proxy local, para programas que não são em Go
- [Ameaças e proteções](security.md): o que é protegido e o que fica com você
- [Taxa de acerto](accuracy.md): quanto ela encontra e como isso foi medido

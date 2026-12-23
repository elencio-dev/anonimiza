# Fase 1: consolidar a versão atual

Status: resolved

## Problem Statement

Quem adota a biblioteca precisa confiar que um marcador nunca aponta para outra pessoa, que um pseudônimo gravado hoje será o mesmo amanhã e que a API não muda sem aviso. A auditoria encontrou casos em que isso não vale.

## Solution

Corrigir os casos encontrados, fixar em testes a API, os marcadores e os pseudônimos, e documentar o que é garantido.

## User Stories

1. Como desenvolvedor, quero que um marcador escrito por alguém em uma mensagem anterior nunca passe a indicar um dado novo, para não mostrar dados de outra pessoa.
2. Como desenvolvedor, quero que a reversão devolva o texto exato, inclusive com barras invertidas e textos colados ao dado.
3. Como desenvolvedor, quero que uma `Session` declarada sem construtor funcione, para não derrubar o programa.
4. Como desenvolvedor, quero que opções só valham na criação da sessão, para não haver disputa entre goroutines.
5. Como analista, quero que os pseudônimos já gravados não mudem com a versão do Go nem com refatorações.
6. Como analista, quero saber o que o descarte faz em sessões com chave.
7. Como mantenedor, quero que uma mudança incompatível na API quebre um teste.
8. Como mantenedor, quero fuzzing no CI.

## Implementation Decisions

- Os marcadores literais de qualquer texto passado à sessão ficam reservados nela.
- A configuração fica separada da sessão e não muda depois de criada; `Option` deixa de receber a sessão.
- O valor zero de `Session` equivale a uma sessão sem opções.
- A normalização e a mensagem do HMAC fazem parte do contrato: ver o ADR 0004.

## Testing Decisions

Os mesmos três pontos de antes: API pública, comando e camada diante de um servidor local. Os pseudônimos esperados vêm do `openssl`, não do código testado.

## Out of Scope

Novos tipos de dados, streaming, persistência de sessões e a versão 1.0.

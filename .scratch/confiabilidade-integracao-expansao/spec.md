# Confiabilidade, integração e expansão (fases 2 a 8)

Status: resolved

## Problem Statement

A detecção ainda deixa passar documentos comuns e nomes sem palavra que os anuncie, respostas em streaming chegam com marcadores, e quem não programa em Go não consegue usar a camada de proteção. Falta também dizer com clareza o que é protegido, o que não é e como ajudar o projeto.

## Solution

Primeiro confiabilidade, depois integração, por último expansão: medir e melhorar a detecção, reforçar as sessões, reverter streaming por provedor, oferecer um proxy local e documentar ameaças, limites e contribuição. Sem dependências e sem mudar marcadores nem pseudônimos já gravados.

## Implementation Decisions

- Um corpus para melhorar a detecção e outro, separado, só para medir. Os testes recusam piora.
- Conhecimento de provedores só no pacote opcional `providers` (ADR 0005).
- Outras linguagens e agentes pelo proxy local (ADR 0006).
- Arquivos, imagens e áudio fora do escopo (ADR 0007).
- Auditoria e logs têm quantidades, nunca valores.

## Testing Decisions

- Servidores que gravam tudo o que recebem provam que os originais não saem.
- Textos aleatórios procuram vazamentos e valores que não voltam, inclusive em streaming.
- Cada defeito corrigido ganhou um teste que falhava antes.

## Out of Scope

- Ler PDF, Word, planilhas, imagens e áudio.
- Bibliotecas próprias em outras linguagens.
- APIs em tempo real por WebSocket: são recusadas.
- Declarar a v1.0.0, que depende de uso real.

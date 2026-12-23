# Evolução do anonimiza até a camada de proteção para IA

Status: ready-for-agent

## Problem Statement

Quem envia textos a serviços externos de IA expõe dados pessoais. A biblioteca atual só reconhece dados com formato próprio, só correlaciona valores dentro de uma sessão, não permite descartar os valores guardados e obriga cada aplicação a escrever a própria integração com a IA.

## Solution

Consolidar a biblioteca e o comando, acrescentar pseudônimos determinísticos com chave, detecção por contexto e uma camada de proteção que se encaixa em qualquer cliente HTTP. Tudo offline, sem dependências externas e sem quebrar a API atual.

## User Stories

1. Como desenvolvedor, quero descartar os valores de uma sessão, para limitar o tempo em que ficam em memória.
2. Como desenvolvedor, quero que marcadores de antes do descarte nunca passem a indicar outra pessoa, para não reverter dados errados.
3. Como operador, quero que sessões e chaves impressas em logs não revelem segredos, para evitar vazamento acidental.
4. Como usuário do terminal, quero anonimizar a entrada padrão ou um arquivo, para usar a ferramenta fora de Go.
5. Como usuário do terminal, quero que falhas saiam na saída de erros com código diferente de zero, para usar o comando em scripts.
6. Como usuário do terminal, quero que mensagens de erro não exponham dados pessoais, para poder guardá-las em logs.
7. Como analista, quero o mesmo pseudônimo para o mesmo dado em sessões diferentes, para correlacionar registros.
8. Como analista, quero que grafias diferentes do mesmo dado recebam o mesmo pseudônimo, para não separar uma pessoa em duas.
9. Como responsável por segurança, quero que chaves curtas sejam recusadas, para que não sejam adivinhadas.
10. Como operador de logs, quero pseudônimos sem guardar os originais, para correlacionar sem criar outra base de dados pessoais.
11. Como desenvolvedor, quero detectar nomes, cidades, endereços, CEP, RG, nascimento e cartão, para proteger mais que documentos.
12. Como usuário atual, quero que a detecção por contexto seja opcional, para que meus resultados não mudem.
13. Como desenvolvedor, quero ligar a camada ao cliente HTTP que já uso, para não escrever integração por provedor.
14. Como usuário final, quero receber a resposta da IA com os valores originais, para que ela faça sentido.
15. Como desenvolvedor, quero decidir quais respostas podem ser revertidas, para controlar o acesso aos originais.
16. Como responsável por segurança, quero que pedidos não inspecionáveis falhem, para que nada saia sem proteção.
17. Como responsável por segurança, quero isolamento entre usuários que compartilham o cliente HTTP.
18. Como desenvolvedor, quero reverter marcadores que a IA alterou levemente, para que a resposta não venha incompleta.
19. Como mantenedor, quero precisão, recall e F1 de cada modo de detecção, para acompanhar regressões.

## Implementation Decisions

- A sessão continua sendo o único módulo que relaciona marcadores e valores; ganha descarte e opções novas.
- A chave é um tipo próprio, criado por um construtor que recusa menos de 32 bytes.
- Pseudônimos seguem o ADR 0001; detecção por contexto, o ADR 0002; camada, o ADR 0003.
- A detecção por contexto usa a mesma tabela de detectores, com um gatilho antes do dado.
- A camada altera textos, chaves e números do JSON que contenham dados pessoais e preserva o resto byte a byte. (Ampliado na revisão: ver o ADR 0003.)
- Respostas em streaming passam sem reversão, com os marcadores visíveis.
- O comando recebe a chave por variável de ambiente, nunca por argumento.

## Testing Decisions

Testes observam comportamento em três pontos: a API pública da biblioteca, a execução do comando (argumentos, entradas, saídas e código) e a camada diante de um servidor HTTP local. Os testes existentes são o modelo. A avaliação de qualidade usa textos sintéticos com respostas escritas à mão.

## Out of Scope

- Modelos de NLP.
- Reversão de respostas em streaming.
- Sessões persistidas em disco.
- Inspeção de imagens, áudio e arquivos.
- Garantia de conformidade com a LGPD.

## Further Notes

A licença e o endereço definitivo do módulo dependem do dono do projeto.

Depois da implementação, o código e a documentação principal passaram para o inglês; `README.pt-BR.md` e `docs/pt-BR/` mantêm a versão em português.

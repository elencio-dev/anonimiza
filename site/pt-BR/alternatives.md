# Alternativas

Verificado em 23 de dezembro de 2026, pela documentação de cada projeto. No alcatraz e no wuming, lemos também o código do CNPJ. Não executamos nenhum deles nem comparamos o acerto: meça com [os seus textos](accuracy.md#meca-nos-seus-textos). Esses projetos mudam rápido; confira as páginas deles.

Este projeto serve para quem quer trocar dados brasileiros, incluindo nomes e endereços, por regras e sem modelo treinado, e restaurar a resposta, em Go ou por um [proxy local](proxy.md). Outro pode servir melhor a você:

## Feitos para dados brasileiros

- [sentinela-lgpd](https://github.com/ricardofrugoni/sentinela-lgpd) (C++): o mais parecido com este, com ferramenta de linha de comando, proxy e streaming. **Escolha-o** se prefere um pequeno modelo treinado para nomes e endereços, ou se precisa guardar os valores originais em um arquivo cifrado com senha.
- [redactbr](https://github.com/GuilhermeMikin/redactbr) (Go): CPF, CNPJ, inclusive alfanumérico, e e-mail, com reversão e streaming. **Escolha-o** se esses três bastam e você quer uma biblioteca menor, com marcadores aleatórios.
- [tarja](https://pypi.org/project/tarja/) (Python): 17 tipos de identificadores, incluindo número de processo e cartão do SUS (CNS), com reversão. Não detecta nomes, endereços nem e-mail. **Escolha-o** se trabalha em Python com documentos estruturados.
- [pii-tokens](https://github.com/oLucasAguilar/pii-tokens) (plugin do Claude Code): CPF, CNPJ, e-mail e telefone, com nomes como opção. **Escolha-o** se só quer proteger o que o Claude Code lê.
- [llm-dlp](https://github.com/yurivenancio30/llm-dlp) (Linux): proxy feito para o Claude Code, que cobre também senhas, nomes de servidores, imagens e PDF. **Escolha-o** se um agente de código vê dados internos da sua empresa. A licença, PolyForm Shield, restringe usos concorrentes.

## Feitos para vários países

- [maskwire](https://github.com/Guilherme-Ciano/maskwire) (Go): proxy com streaming, chaves separadas por cliente e registro de auditoria. Cobre CNPJ alfanumérico. A detecção de nomes é uma prévia, e ele não detecta endereços. **Escolha-o** para atender várias equipes ou tratar documentos de muitos países.
- [alcatraz](https://github.com/hoophq/alcatraz) (Go): mais documentos brasileiros, como RENAVAM e CNS, e nomes com um módulo extra que usa um modelo. O reconhecedor de CNPJ só aceita dígitos, e o guia de substituição não descreve reversão. **Escolha-o** para encontrar ou mascarar dados que não precisam voltar.
- [wuming](https://github.com/taoq-ai/wuming) (Go): cobre vários países e pode numerar marcadores. O detector de CNPJ só aceita dígitos. **Escolha-o** para remover dados de muitos países em um programa em Go.

## Ferramentas e serviços maiores

- [Presidio](https://github.com/data-privacy-stack/presidio) (Python): extensível, e também trata imagens. A [lista de tipos](https://github.com/data-privacy-stack/presidio/blob/main/docs/supported_entities.md) não tem nenhum do Brasil; CPF e CNPJ estão em uma [contribuição aberta](https://github.com/data-privacy-stack/presidio/pull/2281). **Escolha-o** se quer combinar modelos e regras próprias.
- [LiteLLM](https://docs.litellm.ai/docs/proxy/guardrails/pii_masking_v2): gateway para muitos serviços de IA. Tem [padrões](https://github.com/BerriAI/litellm/blob/main/litellm/proxy/guardrails/guardrail_hooks/litellm_content_filter/patterns.json) para CPF, CNPJ numérico, RG, CEP e telefone, e consegue restaurar dados mascarados com o Presidio. **Escolha-o** se já o usa e esses tipos bastam.
- [Azure Language](https://learn.microsoft.com/en-us/azure/ai-services/language-service/personally-identifiable-information/concepts/entity-categories-list): serviço pago, com uma cota grátis. Detecta nomes, endereços, CPF, CNPJ e RG, e [aceita português do Brasil](https://learn.microsoft.com/en-us/azure/ai-services/language-service/personally-identifiable-information/language-support). **Escolha-o** se quer um fornecedor por trás e pode enviar o texto a ele, ou rodar o [contêiner](https://azure.microsoft.com/en-us/pricing/details/language/) dele.

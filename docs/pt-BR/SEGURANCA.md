# Segurança

[English](../../SECURITY.md) · **Português**

## Relatar uma vulnerabilidade

[Relate em particular](https://github.com/elencio-dev/anonimiza/security/advisories/new) pelo GitHub, e não em uma issue pública. Use dados inventados e inclua um exemplo curto e a versão.

Exemplos de vulnerabilidades:

- a sessão de um usuário devolve os dados de outro;
- valores originais em erros, logs ou pedidos que deveriam ter sido recusados;
- um pseudônimo que pode ser revertido sem a chave;
- uma entrada que trava o programa ou esgota a memória apesar de `MaxBytes`.

Dados que a detecção não encontrou não são uma vulnerabilidade: [abra uma issue](https://github.com/elencio-dev/anonimiza/issues/new/choose) com uma frase inventada.

O projeto é mantido por voluntários, sem prazo garantido de resposta.

## Versões com suporte

Só a versão mais recente recebe correções.

O que a biblioteca protege, e o que não protege, está em [Ameaças e proteções](https://elencio-dev.github.io/anonimiza/pt-BR/security/).

# Como contribuir

[English](../../CONTRIBUTING.md) · **Português**

Obrigado por ajudar. Issues e pull requests são bem-vindos em português ou inglês.

> **Nunca envie dados pessoais reais**, em issues, testes ou capturas de tela. Invente, mantendo o formato que causou o problema. Para um CPF, use `529.982.247-25`.

## Sem escrever código

- **Conte o que a detecção errou.** [Abra uma issue](https://github.com/elencio-dev/anonimiza/issues/new/choose) com uma frase inventada e o que você esperava. É o que mais ajuda.
- **Meça nos seus textos** com o [comando `evaluate`](https://elencio-dev.github.io/anonimiza/pt-BR/accuracy/#meca-nos-seus-textos) e compartilhe os totais. O relatório não tem textos.
- **Melhore a documentação**, em qualquer uma das línguas.

Relate vulnerabilidades [em particular](SEGURANCA.md), e não em uma issue.

## Com código

É preciso ter o Go 1.21 ou mais novo. Para algo maior que uma correção, abra uma issue antes, para combinarmos o caminho.

1. Faça um fork do repositório e crie uma branch.
2. Escreva um teste que falhe e, depois, a mudança que o faz passar.
3. Execute a verificação completa:

    ```sh
    gofmt -l . && go vet ./... && go test -race ./...
    ```

4. Abra um pull request que explique o que muda para quem usa a biblioteca.

### O que observamos

- **Sem dependências**, e compatível com o Go 1.20.
- **Contrato:** marcadores e pseudônimos já gravados não podem mudar. Veja o [ADR 0004](adr/0004-marcadores-e-pseudonimos-fazem-parte-do-contrato.md).
- **Erros e logs nunca têm dados pessoais.**
- **Duas línguas:** a documentação existe em inglês e português, e as duas mudam juntas. Se escrever só em uma, avise e ajudamos com a outra. Código e testes são em inglês.
- **Os termos** vêm do [glossário](GLOSSARIO.md), e [decisões já tomadas](adr/) só são reabertas por um motivo novo.

### Mudar a detecção

`testdata/corpus/dev.txt` tem os exemplos para trabalhar: acrescente os seus ali, com os dados marcados como `{{NOME:Zuleica Prado}}`. Não use `test.txt` nem `informal-held-out.txt` para ajustar nada: eles existem para mostrar se uma melhoria também vale para textos que ninguém olhou. Veja os totais antes e depois com:

```sh
go test -run Corpus -v .
```

Uma melhoria que encontra mais dados, mas troca muito mais por engano, em geral não compensa.

### Acrescentar um provedor de IA

Respostas completas já funcionam com qualquer provedor. Para streaming, escreva uma função como as de [`protect/providers`](../../protect/providers/providers.go) e acrescente eventos gravados, com dados inventados, aos testes.

Ao contribuir, você concorda em licenciar sua contribuição pela [licença MIT](../../LICENSE) do projeto.

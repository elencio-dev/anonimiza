# Contributing

**English** · [Português](docs/pt-BR/CONTRIBUINDO.md)

Thank you for helping. Issues and pull requests are welcome in English or Portuguese.

> **Never send real personal data**, in issues, tests or screenshots. Invent it, keeping the shape that caused the problem. For a CPF, use `529.982.247-25`.

## Without writing code

- **Tell us what detection got wrong.** [Open an issue](https://github.com/elencio-dev/anonimiza/issues/new/choose) with a made-up sentence and what you expected. This is what helps most.
- **Measure it on your texts** with the [`evaluate` command](https://elencio-dev.github.io/anonimiza/accuracy/#measure-it-on-your-texts) and share the totals. The report has no texts.
- **Improve the documentation**, in either language.

Report vulnerabilities [in private](SECURITY.md), and not in an issue.

## With code

You need Go 1.21 or newer. For anything larger than a fix, open an issue first, so that we agree on the approach.

1. Fork the repository and create a branch.
2. Write a test that fails, then the change that makes it pass.
3. Run the full check:

    ```sh
    gofmt -l . && go vet ./... && go test -race ./...
    ```

4. Open a pull request that explains what changes for those who use the library.

### What we look at

- **No dependencies**, and compatibility with Go 1.20.
- **Contract:** markers and pseudonyms already recorded cannot change. See [ADR 0004](docs/adr/0004-markers-and-pseudonyms-are-part-of-the-contract.md).
- **Errors and logs never have personal data.**
- **Two languages:** documentation exists in English and Portuguese, and both change together. If you only write one, say so and we will help with the other.
- **Terms** come from the [glossary](GLOSSARY.md), and [decisions already made](docs/adr/) are only reopened for a new reason.

### Changing detection

`testdata/corpus/dev.txt` has the examples to work with: add yours there, with the data marked as `{{NOME:Zuleica Prado}}`. Do not use `test.txt` or `informal-held-out.txt` to tune anything: they exist to show whether an improvement also holds for texts nobody looked at. See the totals before and after with:

```sh
go test -run Corpus -v .
```

An improvement that finds more data but replaces much more by mistake is usually not worth it.

### Adding an AI provider

Complete answers already work with any provider. For streaming, write a function like those in [`protect/providers`](protect/providers/providers.go) and add recorded events, with made-up data, to its tests.

By contributing, you agree to license your contribution under the project's [MIT license](LICENSE).

# anonimiza

Go library without external dependencies. Code, tests and main documentation are in English.
Sample texts, detection vocabulary and marker names are in Portuguese, the language of the texts it protects.

When changing `README.md`, `GLOSSARY.md`, `CONTRIBUTING.md`, `SECURITY.md` or `docs/adr/`, update the Portuguese version too: `README.pt-BR.md` and `docs/pt-BR/`.
The detailed documentation is the website, in `site/en/` and `site/pt-BR/`, with the same file names. The README only has the essentials.
Build it with `pip install -r site/requirements.txt` in a virtual environment and `.github/site.sh <directory>`.

Detection: tune it with `testdata/corpus/dev.txt` only. Never look at the mistakes in `test.txt` and `informal-held-out.txt`, just at their totals.

Full check: `go vet ./... && go test -race ./...`

Release: pushing a tag publishes it, so only do it when asked. Write the notes in the tag message: `git tag -a vX.Y.Z -m "vX.Y.Z" -m "<notes>"`. See `.github/workflows/release.yml`.

## Agent skills

### Issue tracker

Local markdown files in `.scratch/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default names for the five triage roles. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the root. See `docs/agents/domain.md`.

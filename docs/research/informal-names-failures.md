# Where name detection fails in informal Portuguese

> The totals below are from before the first improvements based on this study. Current ones: `go test -run TestInformalCorpus -v .`

An attempt to break `WithContextDetection` with invented chats, customer service messages and notes. Measured on commit `23bff03`. Nothing in detection was changed.

In this sample, **about half of the names go through**. The main reason is not slang: a name on its own is only found if it is in the `firstNames` list.

## Totals

| Corpus | Precision | Recall | F1 |
|---|---|---|---|
| `dev.txt`, context detection | 97.0% (65 of 67) | 92.8% (64 of 69) | 94.8% |
| `informal.txt`, context detection | 86.8% (33 of 38) | 50.8% (32 of 63) | 64.1% |

Only names, in `informal.txt`: 58 marked, 28 fully replaced (48.3%), 1 in part and 29 missed. Of the 34 names it reported, 5 were not people.

There are 73 texts, 31 of them without any personal data. Reproduce the totals with:

```sh
go test -count=1 -run TestInformalCorpus -v .
```

What separates success from failure is the list and the capital letter:

| How the name is written | Fully replaced |
|---|---|
| Capital letter, first name in `firstNames` | 22 of 24 |
| Capital letter, not in `firstNames` | 1 of 19 |
| Lower case | 5 of 15 |

The only one found outside the list was `Cliente: Deusdete`, because of the label.

## Method

1. The texts were written after reading the format of `dev.txt`, but before opening `names.go` and `context.go`.
2. They were measured, and only then were the rules read to find causes.
3. Each cause was checked with minimal variations, such as the same sentence with a capital letter.

Titles stay outside the marking, as in `seu {{NOME:Raimundo}}`.

**One marking was corrected after measuring**: `{{NOME:Dona Margarida}}` became `Dona {{NOME:Margarida}}`, since it was the only one with the title inside. That turned one partial replacement into a full one. Before it, recall was 49.2% (31 of 63) and F1 62.8%. No text was changed.

## Failures by frequency

Counted by occurrence: 29 missed names, 1 partial, 5 wrong replacements and 1 missed city.

### 1. Capitalized name outside the list: 18 missed

| Type | Count | Examples |
|---|---|---|
| Nicknames and diminutives | 6 | `fala Zé, blz?`, `o Tião é uma figura`, `o Gui ja pagou`, `Neidinha`, `Lelê`, `Matheuzinho` |
| Less common names and spellings | 6 | `oq a Mirtes falou do aluguel?`, `Ubiratan`, `Uélinton`, `Deusdete`, `Potira` (twice) |
| Nicknames from a place | 3 | `o Pará e o Baiano vão montar o palco` (`Pará` twice) |
| Surname alone or foreign name | 3 | `o Schneider do financeiro`, `Okonkwo`, `Mei Ling` |

Cause: at `names.go:102`, a name whose first word is not in `firstNames` (`names.go:230`) needs a known surname. The article does not help: `announced` (`names.go:166`) is only consulted for names that are already in the list. So `a Marlene falou` is found and `a Mirtes falou` is not.

The way out for unknown names, `greeted` (`names.go:141`), requires a comma between the greeting and the name, and only knows the greetings at `names.go:202`. `oi, Zé!` works; `fala Zé, blz?` and `parabéns Lelê!!!` do not.

A related limit: a name found once is not looked for in the rest of the text. In `Cliente: Deusdete`, the label reveals the name (`context.go:120`), but `Em que posso ajudar, Deusdete?`, in the same conversation, still leaks it.

### 2. Known name in lower case: 8 missed

`se a jéssica mandou`, `a tia cida ligou`, `o tonho caiu`, `buscar a sofia`, `o horario da valentina`, `o joao e a maria terminaram`, `o enzo brigou`, `marcos me passa teu cpf`.

Cause: `names.go:182`. In lower case, an article is not enough; one of the words in `nameAnnouncers` (`names.go:188`) must come before it. `falei com a jéssica` is found, `se a jéssica mandou` is not. Details:

- `tia` is not in `nameAnnouncers`: `dona cida` is found, `tia cida` is not.
- A name that starts the text has no word before it, so it is always rejected (`names.go:167`). In `marcos me passa (...) valeu marcos`, only the second is replaced.
- `sofia` is in `ambiguousNames`, which are never accepted alone in lower case (`names.go:120`), not even in `com a sofia`.

### 3. Wrong replacements: 5

| Text | Replaced | What it is |
|---|---|---|
| `fui na Casas Bahia e na Marisa` | `Marisa` | store |
| `la pros lados de Domingos Martins` | `Domingos Martins` | town |
| `A Ana Maria do mercado é boa?` | `Ana Maria` | cake |
| `O Pedro Álvares Cabral é o colégio ali` | `Pedro Álvares Cabral` | school |
| `na Augusta com a Oscar Freire` | `Oscar Freire` | street |

Causes:

- A capitalized name in the list is accepted alone almost anywhere (`names.go:127-136`). `na` before it, which suggests a place, is not considered.
- With a surname or a second name, it is accepted before the check of ambiguous words (`names.go:100`). That is why `domingos` in `alsoWords` and `oscar` in `ambiguousNames` make no difference here.
- Words such as `colégio` only prevent it when they come right before the name and have a capital letter (`names.go:71`). `O colégio Pedro Álvares Cabral` is also replaced.

The other 26 texts without personal data had no replacements, including `Zé Delivery`, `Santos`, `São Jorge`, `Natal`, `Mercedes`, `Socorro` and `Dom Casmurro`.

### 4. Name outside the list, in lower case: 2 missed

`oi lu, vc viu`, `vlw brunao, tmj`. Both causes above apply. Greeting words do not help, since `greeted` requires a capital letter (`names.go:143`).

### 5. Smaller groups: 1 each

- **Ambiguous name after an article**: `nossa a Rosa tá linda`. At `names.go:119-125`, `Rosa` requires an announcing word as well as the article. `falei com a Rosa` is found.
- **Abbreviated middle name**: in `Rosângela M. Tavares`, `Tavares` leaks, because `joined` (`names.go:159`) only accepts spaces between words. It works after `Nome:`, whose expression accepts a period (`context.go:20`).
- **City in lower case**: `moro em feira de santana`. The city detector requires capital letters (`context.go:116-117`).

### Not counted by the totals

`RAYSSA ME LIGA URGENTE` is replaced **entirely**. After a known first name, any capitalized word is taken as part of the name (`names.go:93`). The measurement only checks whether a finding overlaps the data, so this counts as correct. Precision is therefore optimistic in texts all in capital letters.

## Limits of the sample

- **It is small.** With 58 names, the 95% interval for their recall is roughly 36% to 61% (Wilson), and it treats names as independent, which they are not in the same text. Groups with 1 to 3 cases show that a failure exists, not how common it is.
- **It was written to break detection.** Unusual names, nicknames and lower case are probably more common here than in real conversations. The totals do not estimate real use.
- **It was written by an AI model**, not collected. Real typing errors, regional slang and long conversations may differ. The proportion of each origin was not planned.
- **It was not fully blind.** The author knew that detection uses rules and lists and had read `dev.txt`, but not which words were in them.
- **Some markings are debatable**: whether `o Pará` is personal data depends on the context. Trips and places that do not say where someone lives were not marked.
- **It stops being independent if used to improve detection.** After that, a new set of texts is needed to know whether an improvement holds.

# How people are named in informal Brazilian Portuguese

Research for name detection (`WithContextDetection`), 23 December 2026. Nothing here is a decision.

> Afterwards, recommendations 1 (within the same text), 2 and 3 (from general knowledge, not from the counts) were implemented, and part of 4. "Today" below means before that.

How to read it:

- **Fact**: stated by a source that was opened, with its link.
- **Measured**: obtained by running the library at commit `23bff03`, or its lists against public counts.
- **Hypothesis**: our own reasoning, not verified.

All example sentences are invented. `testdata/corpus/test.txt` was not opened.

## Summary

- The most valuable gap is not a missing list. The library finds `Kiyomi` in "Oi, Kiyomi!" and then lets "A Kiyomi ligou" through in the same text. A name it already knows still leaks.
- The first-name list covers about 73% of the people in the 2010 census counts. The remaining 27% are spread over a long tail, so context must do part of the work.
- "X ligou" does not prove that X is a person. Companies call, answer and inform too. The words that only go with people, such as kinship and "aqui é a", are safer.
- No public dataset of informal Brazilian Portuguese that measures person names in private chat was found. Every gain predicted below is therefore a hypothesis until it is tested.

## What the library does today

Measured, with one session per sentence.

| Found | Missed |
| --- | --- |
| "Oi, Kiyomi, tudo bem?" | "Oi Kiyomi, tudo bem?", "Bom dia Kiyomi!" (no comma) |
| "minha irmã Kiyomi", "dona Kiyomi" | "tia Kiyomi", "prima Kiyomi", "minha vizinha Kiyomi", "meu amigo Jorel" |
| "me chamo Kiyomi", "falei com a juliana" | "juliana me ligou", "o carlos ligou" |
| "Zeca ligou", "Gabi ligou", "Bia ligou" | "Chico ligou", "Zé ligou", "Lari ligou", "Aninha ligou", "Rafinha chegou" |
| "23/12/2026 10:32 - Juliana: cheguei" | "23/12/2026 10:32 - Kiyomi: cheguei" |
| "Juliana ligou" | "Vagner ligou", "Emily ligou", "Ítalo ligou" |
| | "Kiyomi ligou", "aqui é a Kiyomi", "sou o Jorel", "me chamo kiyomi" |
| | "Juliana😀 chegou", "@Juliana vem hoje?" |

## 1. Forms that names take

### Nicknames and diminutives

- **Fact**: a study of 136 nicknames of 100 common Brazilian names found that 48.5% keep the start of the name, 22.8% keep the stressed syllable, 16.2% keep both, and 12.5% are diminutives. Leaving diminutives out, all have one syllable (52%) or two (48%) ([Marangoni Junior, 2022](https://seer.ufrgs.br/index.php/cadernosdoil/article/download/130495/90000/588716)).
- **Fact**: its examples include Juliana > Ju, Adriana > Dri, Larissa > Lari, Francisco > Chico, Antônia > Tônia, José > Zé, Ana > Aninha and César > Cesinha. The study lists possible forms and does not measure how often they are used (same source).
- **Hypothesis**: generating nicknames by rule is dangerous here. Half are one syllable, and cutting names yields common words and abbreviations: "Fé", "Sol", "Mar", "Vi", "Lu". A closed list is safer.

### Lower case, missing accents and spelling

- **Fact**: losing capital letters hurts even trained models. In English, one model fell from 92.45 to 34.46 F1 on lower-cased news. On tweets, the model trained only on normal text reached 58.63 in finding entities of any type, and 66.14 when lower-cased text was added to training ([Mayhew et al., 2019](https://arxiv.org/pdf/1903.11222)).
- **Fact**: IBGE counts each spelling separately (Luis and Luiz, Ian and Yan) and records no accents ([technical note, 2025](https://censo2022.ibge.gov.br/nomes/nota_tecnica/notatecnica.pdf)).
- **Measured**: the library already ignores accents. Lower case and spelling variants (Vagner, Emily) are what is missing.

### Other forms

- **Fact**: vocatives in spoken Brazilian Portuguese include first names, diminutives ("Rafinha"), nicknames, kinship ("meu irmão") and words such as "cara", "gente" and "querida". Of 119 vocatives, 74 (62%) came at the end of the utterance and 21 at the start ([Santos, 2020](https://www.bdtd.uerj.br:8443/bitstream/1/16667/2/Dissertacao%20-%20Lays%20Fernandes%20dos%20Santos%20-%202020%20-%20Completa.pdf)). The corpus is eight scripted humour videos, not written messages.
- **Hypothesis**: a vocative at the end, as in "me liga, Kiyomi", is common in chat too. It is also where "amor", "gente" and "querida" appear, so it needs a list of words to refuse.
- **Not established**: how frequent surnames alone, emoji next to names and @ mentions are. In WhatsApp, what follows @ may be a contact name or a number, depending on how the text was copied. We found no source to confirm it.

## 2. Words that show a person

### What sources say

- **Fact**: the article ("a Maria") depends on the region. In recordings of educated speech from state capitals, it came before 17% of personal names in Recife, 32% in Salvador, 43% in Rio de Janeiro, 79% in Porto Alegre and 87% in São Paulo. It is more likely with people close to the speaker (Callou e Silva, 1997, reported by [Souza, 2024](https://seer.ufu.br/index.php/dominiosdelinguagem/article/download/70431/38453/334247)).
- **Hypothesis**: a rule that needs the article would therefore protect people in São Paulo more than in Recife. The article may help, but must not be required.
- **Fact**: organization names often stand for the people in them, as in "IBM announced". In an English news-type benchmark, 161 of 842 organization mentions (19%) were of this kind ([Markert and Nissim, 2007](https://aclanthology.org/S07-1007.pdf)).
- **Hypothesis**: Portuguese behaves the same: "o Nubank ligou", "a Vivo disse", "a escola avisou", "Recife respondeu".

### How safe each clue is

The table is a hypothesis, to be tested. "Unknown word" means capitalized and in no list.

| Clue | Example | Also with brands, places or products? | Enough for an unknown word? |
| --- | --- | --- | --- |
| Introducing oneself | "aqui é a Kiyomi", "me chamo Jorel" | "aqui é a Vivo", "aqui é o suporte". Rare after "me chamo" | Yes for "me chamo"; others need a refusal list |
| Kinship | "minha tia Kiyomi" | Rarely: "Tia Nastácia" and shop names | Yes |
| Social relation | "meu amigo Jorel", "a vizinha Kiyomi" | Rarely: "parceiro Nubank" | Yes, without "parceiro" |
| Body, health, family, feelings | "Kiyomi chorou", "Kiyomi engravidou" | Rarely | Yes, but rare |
| Message to someone | "avisa o Jorel", "fala com a Kiyomi" | Often: "fala com a Claro" | No |
| Speech and contact | "Kiyomi ligou", "Kiyomi disse" | Often | No, needs a second clue |
| Movement | "Kiyomi chegou", "Kiyomi saiu" | Often: "o Sedex chegou", "o iPhone chegou" | No |
| Payment and work | "Jorel pagou", "Jorel assinou" | Often: "a Unimed pagou" | No |
| Article alone | "a Kiyomi" | Always possible: "a Shopee" | No |

## 3. Public lists

| List | Content | Licence | Limits |
| --- | --- | --- | --- |
| [IBGE, Nomes no Brasil 2022](https://censo2022.ibge.gov.br/nomes/nota_tecnica/notatecnica.pdf) | First names and surnames of 203 million people, by sex, period, state and city | Not confirmed: the IBGE pages that might state it refused our access | Only names with 20 or more people in Brazil, 15 in a state, 10 in a city. No accents |
| [datasets-br/prenomes](https://github.com/datasets-br/prenomes) | 64,458 first names from the 2010 census, by decade | [PDDL](https://raw.githubusercontent.com/datasets-br/prenomes/master/datapackage.json), declared by the repository. Whether IBGE allows it was not verified | First names only, no region |
| [Brasil.IO, genero-nomes](https://brasil.io/dataset/genero-nomes/) | First names of the 2010 census with sex | [CC BY-SA 4.0](https://github.com/turicas/genero-nomes): credit and same licence for shared data | Share-alike is awkward inside a library with a different licence |
| [Wikidata](https://www.wikidata.org/wiki/Wikidata:Licensing) | Structured data, including items for names | CC0 | Coverage of Brazilian nicknames not measured |

No list of Brazilian nicknames with a clear licence was found. The 136 forms studied by Marangoni Junior are the best reference found, but the paper is not a dataset.

### Coverage and bias

- **Measured** with the 2010 counts of `datasets-br/prenomes`: the library's 976 first names cover 72.9% of the 179 million people counted. By decade, coverage stays between 71.3% (1990s) and 76.4% (1950s), so there is little generation bias. For comparison, the 1,000 most frequent names cover 78.3%, 2,000 cover 85.4%, 5,000 cover 91.9% and 10,000 cover 95.3%.
- **Measured**: frequent names that are missing include Vagner, Gabriele, Valmir, Italo, Naiara, Valdeci, Luciane, Lucimar, Nilza, Emily and Kauan.
- **Measured** with the 300 most frequent names of four states in 2022, from the [IBGE service](https://servicodados.ibge.gov.br/api/v3/nomes/2022/localidade/0/ranking/nome): the library knows 99.1% of the people with those names in SP, 97.8% in RS, 96.4% in MA and 96.3% in AM. The bias toward the Southeast is small among common names. The long tail was not compared.
- **Measured**: a census hardly covers nicknames. It counts registered names, so Chico appears 1,023 times, Lu 373 and Bia 2,318, far fewer than their use suggests.
- **Fact**: in a test of two commercial tools and one open one with customer-service sentences in English, names were missed 22% of the time on average, and results varied from 6% to 100% depending on the sentence. The highest error rates were for names associated with Black and with Asian and Pacific Islander people, though not in every tool and dataset ([Mansfield et al., 2022](https://arxiv.org/pdf/2205.04505)).
- **Hypothesis**: a list ordered by frequency has the same effect in Brazil. It fails more for Japanese, Indigenous, African, Arab and recent immigrant names, which are individually rare. IBGE's minimum of 20 people removes the rarest. We found no Brazilian measurement by ethnic group.

## 4. What studies report

- **Fact**: for citizens' comments on bills in Brazilian Portuguese, a fine-tuned BERT scored around 70% F1 for every category, people included. On the formal bills, the category for people reached 96.72% ([Costa, UFG, 2023](https://files.cercomp.ufg.br/weby/up/1289/o/DIssertacao_Final_corrigida.pdf)). Comments are informal but public, and mostly cite politicians.
- **Fact**: the same dissertation reports that the best result in an international competition on emerging entities in informal English (W-NUT 2017) was slightly above 40% F1.
- **Fact**: in informal English e-mail, adding dictionaries of names to basic features raised F1 from 68.1 to 82.0 in one collection and from 59.0 to 78.6 in another. The authors attribute it to the weak context in e-mail ([Minkov et al., 2005](https://aclanthology.org/H05-1056.pdf)).
- **Fact**: they then searched for every name already found in the other messages, with variations such as first name alone, after filtering out ambiguous words. Relative to the previous result, recall rose between 4.7% and 8.5%, and precision fell between 0.9% and 3.8% (same source).
- **Fact**: [COVID19.BR](https://sol.sbc.org.br/index.php/dsw/article/view/17422) has WhatsApp messages in Portuguese, but from public groups and labelled for misinformation, not for names.

These are trained models, and their scores cannot be compared with those of this library. What transfers is the direction: lists matter a lot in short texts, repetition helps, and case cannot be trusted.

## 5. What fits a library of rules

| Idea | Fits? | Why |
| --- | --- | --- |
| Look again for names already found | Yes | The session already keeps the values |
| More kinship and introduction words | Yes | Small lists, same mechanism as today |
| Sender of a chat line | Yes | Fixed format |
| More names and a closed list of nicknames | Yes | A few kilobytes per thousand names |
| Unknown word with a verb | Partly | Only with a second clue and a list of brands and places |
| Nicknames generated by rule | No | Collide with common words |
| All 64,000 census names | No | Rare names that are also words would cause many mistakes |
| Trained model | No | Rejected in [ADR 0002](../adr/0002-context-detection-is-optional.md) |

## Recommendations

In order of value. The order is our judgement: only the current behaviour was measured, not the gains. Tests should use new invented sentences, written before the rule by someone who does not know it, plus `dev.txt`. Rules 1 and 4 need sentences without people in at least the same number.

### 1. Recognize again a name the session already found

After a name is found by any rule, look for its other mentions in the same text and in later texts of the session, including the first name alone.

- **Would detect**: "Oi, Kiyomi! [...] A Kiyomi ligou", and "Kiyomi pagou" after "cliente Kiyomi Tanaka".
- **Could replace by mistake**: "Oi, Vitória! Que vitória do time", "a rosa murchou" after "dona Rosa". A first mistake would also repeat itself through the conversation.
- **Precaution**: require a capital letter if the word is in `ambiguousNames`, `alsoWords` or the word lists, and never repeat words of fewer than three letters.
- **How to prove it wrong**: write 30 conversations that cite a person two or more times, half with names that are also words. Reject it if it finds less than half of the repeated mentions missed today, or if it adds more than one wrong replacement for every ten right ones.
- **Open question**: whether "Kiyomi" and "Kiyomi Tanaka" should share a marker. Today different texts get different markers, and changing that touches [ADR 0004](../adr/0004-markers-and-pseudonyms-are-part-of-the-contract.md).

### 2. Accept more words that only go with people

Add kinship ("tia", "tio", "avó", "vó", "primo", "prima", "sogra", "padrinho"), relations after a possessive ("meu amigo", "minha vizinha") and introductions ("aqui é a", "sou o", "quem fala é"; "me chamo" already works with a capital letter). Accept a greeting without a comma.

- **Would detect**: "tia Kiyomi passou aqui", "meu amigo Jorel", "aqui é a Kiyomi", "Oi Kiyomi, tudo bem?".
- **Could replace by mistake**: "aqui é a Vivo", "sou o Gerente", "Oi Nubank, tudo bem?", "Bom dia Brasil!".
- **Precaution**: refuse roles, brands and places in introductions and greetings. Leave lower case ("minha irmã kiyomi") for later, since "minha tia viajou" has the same shape.
- **How to prove it wrong**: 20 sentences with an unknown name and 20 with a brand, role or place for each group of words. Reject any group in which more than one in ten replacements is wrong.

### 3. Complete the first names and add a closed list of nicknames

Add the most frequent missing names, reviewed by hand, and nicknames such as Chico, Zé, Lari, Aninha, Pedrinho, Rafinha and Fernandinha. Confirm the licence of the counts first.

- **Would detect**: "Vagner ligou", "Emily ligou", "Chico chegou", "Aninha vem hoje".
- **Could replace by mistake**: "Conceição" as a place, "Aparecido", "Jane" in a brand, "Chico" in "Velho Chico", "Mari" as a town.
- **Precaution**: put names that are also words or places in `ambiguousNames`. Leave out nicknames of two letters, such as Lu, Ju and Fê, unless a strong clue precedes them.
- **How to prove it wrong**: going from 976 to about 2,000 names should raise coverage of the 2010 counts from 73% to about 85%. Reject it if coverage stays below 80% after the manual review, or if a public text without people, such as a set of laws or product descriptions, gets more wrong replacements than today.

### 4. Combine two weak clues for names without an announcement

Two separate rules. A **known** name in lower case is accepted before a verb of contact ("ligou", "disse", "falou", "mandou"). An **unknown** capitalized word needs such a verb and a second clue, such as "me", "pra mim" or a family word nearby.

- **Would detect**: "juliana me ligou", "o carlos falou que vem", "Kiyomi me ligou ontem".
- **Would still miss**: "Kiyomi ligou", on purpose, since "Nubank ligou" is identical in form.
- **Could replace by mistake**: "Nubank me ligou", "Recife me ligou", "a vitoria disse tudo".
- **Precaution**: exclude ambiguous names in lower case, and keep a list of large brands, states and capitals.
- **How to prove it wrong**: 40 sentences with people and 40 with companies, places and products, using the same verbs. Test each rule alone. Reject the second one if more than one in ten replacements is wrong, which is likely with brands outside the list.

### 5. Recognize who sent a line in a copied conversation

WhatsApp exports have a date, a time and the sender before a colon. A library that reads them documents headers such as `12/08/2016, 16:20 - username:` and accepts others, with brackets for example ([whatstk](https://whatstk.readthedocs.io/en/latest/_modules/whatstk/whatsapp/parser.html)).

- **Would detect**: "23/12/2026 10:32 - Kiyomi: cheguei" and "[23/12/2026 10:32] Kiyomi Tanaka: cheguei". With recommendation 1, the name would then be found in the messages as well.
- **Could replace by mistake**: "23/12/2026 10:32 - Erro: falha no envio", "10:32 - Suporte: bom dia".
- **Precaution**: require date and time at the start of the line, and refuse log and role words.
- **How to prove it wrong**: 10 invented conversations in the Android and iOS formats and 10 logs of programs. Reject it if any common log level or role is replaced, or if real exports turn out to use another format. We did not check an export ourselves.

## Problem noticed along the way

Measured: in text all in capitals, the words after a known name are taken as part of it. "CARLOS PAGOU O BOLETO" becomes "[NOME_1]", and "JULIANA LIGOU" too. The name is protected, but the meaning is lost. "Juliana Vai Hoje" has the same result.

## What could not be found out

- How often each form of name (nickname, lower case, surname alone, @, emoji) appears in private chat. No open and annotated source was found.
- Detection errors by ethnic group or region for Brazilian names.
- The licence of IBGE's name counts.
- Whether IBGE's 2022 counts can be downloaded in full. Only the ranking pages were used, from a service whose documentation we could not open.
- How many wrong replacements each recommendation causes in practice. None was implemented.
- Whatever a longer search would show: this was a short round, and only sources that were opened are cited.

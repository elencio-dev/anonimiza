# Limitations and LGPD

- **By default, it does not detect names, addresses, RG, birth dates, cards or the other kinds that depend on context.** With `WithContextDetection`, it detects some of them.
- Even with context, it does not detect uncommon names without a word announcing them, or cities on their own. Names in lower case are only detected if they are common, and first names alone in lower case also need a word such as "com" or "tia" before them, or what the person did, as in "juliana me ligou". First names that are also words or places, such as Clara and Vitória, need another name or something said only of people, as in "falei com a Clara".
- It does not detect names with escaped accents (`Jo\u00e3o`) in plain text. In JSON, the layer decodes them.
- Documents such as PIS, CNH, plates and bank accounts are only detected after a word that announces them.
- It does not detect health data or other sensitive information, such as religion or political opinion.
- It does not read [files, images or audio](decisions/0007.md). Extract the text first.
- It does not detect spelled out data ("arroba", "cinco dois nove") or digits separated one by one.
- Without a word such as "tel" before them, it does not detect landlines without area code, unformatted ten-digit landlines, or mobiles without area code and hyphen.
- In tables such as CSV, the title of a column does not help detection: a name or RG alone in a cell is often missed.
- It does not look inside what is already written like a pseudonym, such as `[CPF_A52998224725BCDE]`.
- Without a key, the same CPF with and without a mask gets different markers, so that restoring returns the exact text.
- The session keeps the original values in memory. Whoever has the session can restore the data. `Discard` overwrites the stored values, but not the texts that the application received or gave.

## Responsibilities and LGPD

The result is pseudonymization, not anonymization: it can be reversed, and the rest of the text may still identify someone. Using the library does not, by itself, ensure compliance with the LGPD, the Brazilian data protection law. Whoever integrates it must:

- evaluate detection with real texts from their own case;
- isolate sessions, protect the key and define who may restore;
- decide whether what is not detected can be sent to the external service.

What the sources say, checked on December 23, 2026 (this is not legal advice):

- Data is no longer personal only if the anonymization cannot be reversed with one's own means or reasonable efforts ([LGPD, article 12](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2018/lei/l13709.htm), in Portuguese).
- In a **preliminary** study, the ANPD, the Brazilian data protection authority, says that pseudonymized information is still personal data, and lists pseudonymization among the ways to reduce risks ([page 21](https://www.gov.br/anpd/pt-br/assuntos/regulacao/agenda-regulatoria-1/cp-estudo-preliminar_anonimizacao_e_pseudon.pdf/@@display-file/file), in Portuguese). The subject was still open in its [regulatory agenda](https://www.gov.br/anpd/pt-br/assuntos/regulacao/agenda-regulatoria-1).

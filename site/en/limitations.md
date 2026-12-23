# Limitations and LGPD

- **By default, it does not detect names, addresses, RG, birth dates or cards.** With `WithContextDetection`, it detects some of them.
- Even with context, it does not detect names in lower case, first names alone, uncommon names without a word announcing them, or cities on their own.
- It does not detect names with escaped accents (`Jo\u00e3o`) in plain text. In JSON, the layer decodes them.
- It does not detect bank, health or other sensitive data.
- It does not detect spelled out data ("arroba", "cinco dois nove") or digits separated one by one.
- It does not detect landlines without area code, unformatted ten-digit landlines, or mobiles without area code and hyphen.
- Without a key, the same CPF with and without a mask gets different markers, so that restoring returns the exact text.
- The session keeps the original values in memory. Whoever has the session can restore the data. `Discard` frees that memory, but does not overwrite it.

## Responsibilities and LGPD

The result is pseudonymization, not anonymization: it can be reversed, and the rest of the text may still identify someone. Using the library does not, by itself, ensure compliance with the LGPD, the Brazilian data protection law. Whoever integrates it must:

- evaluate detection with real texts from their own case;
- isolate sessions, protect the key and define who may restore;
- decide whether what is not detected can be sent to the external service.

# Anonimiza

**English** · [Português](docs/pt-BR/GLOSSARIO.md)

Protection of texts in Portuguese that contain Brazilian personal data, before they leave the control of whoever holds them.

## Language

**Personal data**:
A stretch of text that identifies or helps identify someone.
_Avoid_: sensitive information, PII

**Kind**:
The category of a piece of personal data, such as CPF, e-mail or name.
_Avoid_: class, entity, type

**Finding**:
A stretch that detection decided to treat as personal data.
_Avoid_: match, occurrence

**Marker**:
The text in brackets that takes the place of personal data.
_Avoid_: token, placeholder, mask

**Numbered marker**:
A marker that only has meaning within the session that created it.

**Pseudonym**:
A marker that is always the same for the same personal data and the same key, in any session.
_Avoid_: hash

**Key**:
The secret that pseudonyms depend on. Whoever has it can find short data, such as CPF, by trial and error.

**Scope**:
The customer or purpose for which a key of its own is derived, so that its pseudonyms do not match others.

**Session**:
The relation between markers and original values of a conversation or user.
_Avoid_: context, vault

**Store**:
The set of sessions of an application, one for each user or conversation.
_Avoid_: cache, vault

**Restore**:
To replace markers with the original values the session knows.
_Avoid_: deanonymize, decrypt

**Discard**:
To make the session forget the original values. Markers already issued can no longer be restored.

**Redact**:
To replace data with a marker without a number, which no session can restore.
_Avoid_: anonymize, delete

**Format detection**:
Recognition of data that has a shape of its own and, usually, a check digit.

**Context detection**:
Optional recognition of additional data, mostly from the surrounding words. It is a heuristic: it is wrong more often than format detection.

**Protection layer**:
The point between the application and an external service where requests are anonymized and responses restored.
_Avoid_: gateway

**Proxy**:
The program that offers the protection layer to applications in other languages.

**Adapter**:
What tells the protection layer where a provider puts text in the events of a streaming response.
_Avoid_: driver, plugin

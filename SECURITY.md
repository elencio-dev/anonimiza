# Security

**English** · [Português](docs/pt-BR/SEGURANCA.md)

## Reporting a vulnerability

[Report it in private](https://github.com/elencio-dev/anonimiza/security/advisories/new) on GitHub, and not in a public issue. Use made-up data, and include a short example and the version.

Examples of vulnerabilities:

- one user's session returns another's data;
- original values in errors, logs or requests that should have been refused;
- a pseudonym that can be reversed without the key;
- an input that blocks the program or uses up its memory despite `MaxBytes`.

Data that detection did not find is not a vulnerability: [open an issue](https://github.com/elencio-dev/anonimiza/issues/new/choose) with a made-up sentence.

The project is maintained by volunteers, without a guaranteed response time.

## Supported versions

Only the latest version receives fixes.

What the library protects, and what it does not, is described in [Threats and protections](https://elencio-dev.github.io/anonimiza/security/).

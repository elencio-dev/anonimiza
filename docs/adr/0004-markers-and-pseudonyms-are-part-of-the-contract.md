# Markers and pseudonyms are part of the public contract

Markers leave the program: they are stored in logs, databases and conversations. Changing how they are written or computed would silently separate records of the same person, so it counts as an incompatible change, like removing a function.

The contract covers the exported API, the values of the kinds, the marker format and the pseudonym computation: the first 8 bytes, in upper case hexadecimal, of the HMAC-SHA256 of `KIND:normalized value`. Tests compare each kind with codes computed by `openssl`, so that a refactoring or a new version of Go cannot change them unnoticed.

Until v1.0.0, incompatible changes only come in a new minor version (v0.X.0) and are listed in its release notes. From v1.0.0 on, only in a new major version. What detection finds is not part of the contract: it may improve in any version.

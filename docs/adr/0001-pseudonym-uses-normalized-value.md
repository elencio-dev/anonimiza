# Pseudonyms use the normalized value and 64 bits

With a key, `529.982.247-25` and `52998224725` get the same pseudonym, since the goal is to correlate records. The cost is that restoring returns the first spelling seen in the session, not necessarily that of each occurrence. Without a key, numbered markers still tell spellings apart and restoring is still exact.

The pseudonym has 16 hexadecimal digits (64 bits) of the HMAC-SHA256, not the 6 in the original proposal: with 24 bits, half of the databases with about 5 thousand people would have two of them sharing a pseudonym. Punctuation, case, accents and date formats are made equal; abbreviations are not. Changing the length or the normalization changes every pseudonym already recorded.

Collisions are not handled: with 1 million distinct values of the same kind, the chance of having one is about 3 in 100 million.

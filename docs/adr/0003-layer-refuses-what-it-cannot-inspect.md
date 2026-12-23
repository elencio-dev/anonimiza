# The protection layer refuses what it cannot inspect

The layer is an `http.RoundTripper`, not one client per provider, so that it serves any JSON-based AI API. A request whose body it cannot read (upload, compressed body, invalid JSON, another encoding) fails instead of going out unprotected.

For the same reason, JSON keys and numbers are protected too, even though a replaced number becomes a string and may be rejected by the service: a visible error is better than a silent leak.

The exception is binary data in Base64 inside the JSON, such as images and reasoning signatures, which is sent unchanged. Detection cannot read it, and random pieces that look like a CNPJ corrupted about 3% of 200 KB images. A value is only treated this way in a data URL, in a known field or from 1,024 characters on.

Without a session in the request context, each request uses its own. An `http.Client` is usually shared between users, and a single session would let one user's response carry another's data.

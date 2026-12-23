# Streams need adapters, in an optional package

The layer protects requests and complete responses of any JSON-based API without knowing the provider. A streaming response is different: a marker may be split between two events, and only by knowing where each provider puts text can the pieces be joined.

This knowledge is in small functions, the adapters, in package `providers`. The application chooses them in `Transport.Adapters`, and `protect` does not import them. A new provider needs a function, not a change in the layer, and someone who does not use streaming carries nothing extra.

Without adapters, streaming responses arrive with their markers. We chose that over guessing: an event that no adapter recognizes only has its strings restored one by one, which is safe but does not join split markers.

The same package has a minimal client for the best known services. It does not try to replace the official libraries, which work with the layer through their HTTP client or base URL.

# Context detection is optional

Names, addresses and the other kinds added later are only looked for when the session is created with `WithContextDetection`. They are heuristics that are wrong more often and, if on by default, would change results for existing users. An NLP model was rejected because it would require external dependencies or a model file.

# Conversations

Use a session to keep the same markers across messages:

```go
s := anonimiza.NewSession()
defer s.Discard()
s.Anonymize("a@b.com")           // [EMAIL_1]
s.Anonymize("c@d.com e a@b.com") // [EMAIL_2] e [EMAIL_1]
```

Create one session per conversation or user. Sharing it between users would allow restoring someone else's data. `Discard` makes the session forget the original values and overwrites the memory they used.

## Many users

In a web application, `Store` keeps one session for each user or conversation and discards the ones that are not used for some time:

```go
store := anonimiza.NewStore(30 * time.Minute, anonimiza.WithContextDetection())
s := store.Session(userID) // always the same for this user
store.Forget(userID)       // when the user signs out
```

The identifier must come from the login. If the user could choose it, they could choose whose data to restore. With the [AI layer](ai-layer.md#web-applications), a middleware does this for each request.

If your logs use UUID v4 as identifiers, turn Pix off: `anonimiza.NewSession(anonimiza.Ignore(anonimiza.Pix))`.

## What the session guarantees

- The same value gets the same marker, and different values never share one. This also holds when several goroutines use the session.
- A marker that someone wrote in a text, such as `[CPF_1]`, is not issued for other data afterwards.
- After `Discard`, old markers are not restored or reused, and the session can still be used. With a [key](pseudonyms.md), the marker comes from the data: if the same data appears again, its old markers can be restored again.

If someone writes a marker that the session has **already** issued, `Restore` replaces it. That is what makes it possible to send the history again on each message, and another reason not to share a session between users.

When several texts will be read together, call `Reserve` with all of them before anonymizing the first. The [AI layer](ai-layer.md) does this for each request.

A session on its own never forgets values. In a program that runs for a long time, use `Store`, or call `Discard` at the end of each conversation.

## Text that arrives in pieces

An answer that is shown while it is written may split a marker, as in `[CPF` and `_1]`. `Stream` holds back only what may be part of one:

```go
st := s.Stream()
for piece := range pieces {
	fmt.Print(st.Write(piece))
}
fmt.Print(st.Flush())
```

Use `StreamJSON` for pieces of a JSON document, such as the arguments of a tool: it escapes the values.

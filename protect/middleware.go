package protect

import (
	"context"
	"net/http"

	"github.com/elencio-dev/anonimiza"
)

// Middleware gives each request received by a web application the session of its user
// or conversation. Requests that the application sends with that context, through a
// Transport, use it:
//
//	handler := protect.Middleware(store, func(r *http.Request) string { return userID(r) })(mux)
//
// The function id must return an identifier that was authenticated, and not one that
// the user can choose: it decides whose data can be restored. If it is empty, the
// request gets a session of its own, which is discarded when it ends.
//
// What the application receives and answers does not change.
func Middleware(store *anonimiza.Store, id func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var session *anonimiza.Session
			if user := id(r); user != "" {
				session = store.Session(user)
			} else {
				session = store.Temporary()
				defer session.Discard()
			}
			next.ServeHTTP(w, r.WithContext(WithSession(r.Context(), session)))
		})
	}
}

// SessionFrom returns the session set by WithSession or Middleware, or nil.
func SessionFrom(ctx context.Context) *anonimiza.Session {
	s, _ := ctx.Value(sessionInContext{}).(*anonimiza.Session)
	return s
}

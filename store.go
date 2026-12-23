package anonimiza

import (
	"sync"
	"time"
)

// Store keeps one session for each user or conversation, so that one never gets the
// data of another, and discards the ones that are no longer used. It is safe for
// concurrent use. Create it with NewStore.
type Store struct {
	idle    time.Duration
	options []Option

	mu       sync.Mutex
	sessions map[string]*stored
}

type stored struct {
	session *Session
	lastUse time.Time
	timer   *time.Timer
}

// NewStore creates a store whose sessions have the given options and are discarded
// when they are not requested for the idle time. It should be longer than the slowest
// response, which could not be restored after that. NewStore panics if it is not
// positive.
func NewStore(idle time.Duration, options ...Option) *Store {
	if idle <= 0 {
		panic("anonimiza: a store requires an idle time")
	}
	NewSession(options...) // panics now if the options are not valid
	return &Store{idle: idle, options: append([]Option(nil), options...), sessions: map[string]*stored{}}
}

// Session returns the session with this identifier, creating it if needed. The
// identifier must come from a trusted source, such as the authenticated user:
// whoever chooses it chooses whose data can be restored.
func (st *Store) Session(id string) *Session {
	st.mu.Lock()
	defer st.mu.Unlock()
	e := st.sessions[id]
	if e == nil {
		e = &stored{session: NewSession(st.options...)}
		e.timer = time.AfterFunc(st.idle, func() { st.expire(id, e) })
		st.sessions[id] = e
	}
	e.lastUse = time.Now()
	return e.session
}

// Temporary returns a session with the store's options that the store does not keep.
// Discard it after use.
func (st *Store) Temporary() *Session { return NewSession(st.options...) }

func (st *Store) expire(id string, e *stored) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.sessions[id] != e {
		return // already forgotten
	}
	if left := st.idle - time.Since(e.lastUse); left > 0 {
		e.timer.Reset(left)
		return
	}
	st.forget(id)
}

// Forget discards the session with this identifier, as when a user signs out.
func (st *Store) Forget(id string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.forget(id)
}

// ForgetAll discards every session.
func (st *Store) ForgetAll() {
	st.mu.Lock()
	defer st.mu.Unlock()
	for id := range st.sessions {
		st.forget(id)
	}
}

func (st *Store) forget(id string) {
	if e := st.sessions[id]; e != nil {
		e.timer.Stop()
		delete(st.sessions, id)
		e.session.Discard()
	}
}

// Len returns how many sessions the store has.
func (st *Store) Len() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return len(st.sessions)
}

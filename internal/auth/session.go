package auth

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

// Session is one signed-in browser. Sessions live in memory: after a restart people sign in again, which with
// a live Keycloak session takes one redirect.
type Session struct {
	ID       string
	CSRF     string
	Created  time.Time
	LastSeen time.Time

	mu     sync.Mutex
	tokens *Tokens
	// adminTokens are the tokens with the Keycloak admin API's audience (scope kc-admin-api) that the export and
	// import get through a second sign-in. They are used only for the admin API and never sent to the apps.
	adminTokens *Tokens

	renewing sync.Mutex
}

// Renewing waits until no other request refreshes the tokens of the session, and returns the function that lets the next
// one in. The sign-in service accepts each refresh token once and ends the sign-in when one is used again, so the tokens
// must be read again after this.
func (s *Session) Renewing() (done func()) {
	s.renewing.Lock()
	return s.renewing.Unlock
}

// Tokens returns the session's current tokens.
func (s *Session) Tokens() *Tokens {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokens
}

// SetTokens replaces the tokens after a refresh. A refresh that gives no ID token keeps the old one, which is
// still good as a logout hint.
func (s *Session) SetTokens(t *Tokens) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.IDToken == "" && s.tokens != nil {
		t.IDToken = s.tokens.IDToken
	}
	if t.SessionID == "" && s.tokens != nil {
		t.SessionID = s.tokens.SessionID
	}
	s.tokens = t
}

// AdminTokens returns the session's tokens for the Keycloak admin API, or nil.
func (s *Session) AdminTokens() *Tokens {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adminTokens
}

// SetAdminTokens keeps (or, with nil, drops) the tokens for the Keycloak admin API. The session's own tokens stay
// as they are.
func (s *Session) SetAdminTokens(t *Tokens) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.adminTokens = t
}

// Pending is a sign-in that has started and waits for the callback.
type Pending struct {
	State    string
	Nonce    string
	Verifier string
	Next     string
	// Retry marks a sign-in that the portal started again by itself, so it is not started a third time.
	Retry bool
	// Purpose is empty for a sign-in. PurposeCalendar asks for an offline token for the calendar subscription of
	// the person signed in as Subject, PurposeAdminAPI for tokens for the Keycloak admin API; both keep the
	// session's own tokens as they are.
	Purpose string
	Subject string
	Lang    string
	Created time.Time
}

// Purposes of a sign-in other than signing in.
const (
	// PurposeCalendar marks the flow that creates a calendar subscription.
	PurposeCalendar = "calendar"
	// PurposeAdminAPI marks the flow that gets a suite administrator tokens for the Keycloak admin API (the export
	// and import); it keeps the session's own tokens as they are.
	PurposeAdminAPI = "admin-api"
)

// Store keeps sessions and pending sign-ins.
type Store struct {
	Idle time.Duration
	Max  time.Duration
	Now  func() time.Time

	mu       sync.Mutex
	sessions map[string]*Session
	pending  map[string]Pending
}

const (
	pendingTTL = 10 * time.Minute
	maxPending = 10000
)

// NewStore makes an empty store.
func NewStore(idle, max time.Duration) *Store {
	return &Store{Idle: idle, Max: max, Now: time.Now, sessions: map[string]*Session{}, pending: map[string]Pending{}}
}

// Token returns a random URL-safe string with 32 bytes of entropy.
func Token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Create starts a session.
func (st *Store) Create(t *Tokens) *Session {
	now := st.Now()
	s := &Session{ID: Token(), CSRF: Token(), Created: now, LastSeen: now, tokens: t}
	st.mu.Lock()
	defer st.mu.Unlock()
	st.sessions[s.ID] = s
	return s
}

// Get returns a live session and marks it used.
func (st *Store) Get(id string) (*Session, bool) {
	if id == "" {
		return nil, false
	}
	now := st.Now()
	st.mu.Lock()
	defer st.mu.Unlock()
	s, ok := st.sessions[id]
	if !ok {
		return nil, false
	}
	if now.Sub(s.LastSeen) > st.Idle || now.Sub(s.Created) > st.Max {
		delete(st.sessions, id)
		return nil, false
	}
	s.LastSeen = now
	return s, true
}

// Delete ends a session.
func (st *Store) Delete(id string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.sessions, id)
}

// End ends the sessions that a sign-out at the provider ended and returns their ids.
func (st *Store) End(out SignedOut) []string {
	st.mu.Lock()
	defer st.mu.Unlock()
	var ended []string
	for id, s := range st.sessions {
		t := s.Tokens()
		if t == nil {
			continue
		}
		if out.SessionID != "" && t.SessionID != out.SessionID || out.SessionID == "" && (out.Subject == "" || t.Subject != out.Subject) {
			continue
		}
		delete(st.sessions, id)
		ended = append(ended, id)
	}
	return ended
}

// Begin records a pending sign-in. It returns false when too many are pending.
func (st *Store) Begin(p Pending) bool {
	p.Created = st.Now()
	st.mu.Lock()
	defer st.mu.Unlock()
	if len(st.pending) >= maxPending {
		st.sweepLocked(p.Created)
		if len(st.pending) >= maxPending {
			return false
		}
	}
	st.pending[p.State] = p
	return true
}

// Finish takes a pending sign-in by its state. Each state works once.
func (st *Store) Finish(state string) (Pending, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	p, ok := st.pending[state]
	if !ok {
		return Pending{}, false
	}
	delete(st.pending, state)
	if st.Now().Sub(p.Created) > pendingTTL {
		return Pending{}, false
	}
	return p, true
}

// Sweep drops expired sessions and pending sign-ins.
func (st *Store) Sweep() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.sweepLocked(st.Now())
}

func (st *Store) sweepLocked(now time.Time) {
	for id, s := range st.sessions {
		if now.Sub(s.LastSeen) > st.Idle || now.Sub(s.Created) > st.Max {
			delete(st.sessions, id)
		}
	}
	for k, p := range st.pending {
		if now.Sub(p.Created) > pendingTTL {
			delete(st.pending, k)
		}
	}
}

// Len counts live sessions; for tests.
func (st *Store) Len() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return len(st.sessions)
}

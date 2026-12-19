package memory

import (
	"altune/api/auth/internal/core"
	"altune/api/auth/internal/ports"
	"context"
	"maps"
	"sync"
	"time"
)

type claim struct {
	method core.Method
	at     time.Time
}

type data struct {
	users      map[core.UserID]core.User
	identities map[core.IdentityID]core.Identity
	sessions   map[core.SessionID]core.Session
	claims     map[core.SessionID][]claim
	tokens     map[core.TokenSeq]core.RefreshToken
	flows      map[core.FlowID]core.FlowState
	flowOrder  []core.FlowID
	oneTime    map[core.TokenHash]core.OneTimeToken
	factors    map[core.UserID]bool
	nextToken  int64
}

func newData() *data {
	return &data{
		users: map[core.UserID]core.User{}, identities: map[core.IdentityID]core.Identity{},
		sessions: map[core.SessionID]core.Session{}, claims: map[core.SessionID][]claim{},
		tokens: map[core.TokenSeq]core.RefreshToken{}, flows: map[core.FlowID]core.FlowState{},
		oneTime: map[core.TokenHash]core.OneTimeToken{}, factors: map[core.UserID]bool{},
	}
}

func (d *data) clone() *data {
	c := &data{
		users: maps.Clone(d.users), identities: maps.Clone(d.identities), sessions: maps.Clone(d.sessions),
		claims: make(map[core.SessionID][]claim, len(d.claims)), tokens: maps.Clone(d.tokens), flows: maps.Clone(d.flows),
		flowOrder: append([]core.FlowID(nil), d.flowOrder...), oneTime: maps.Clone(d.oneTime), factors: maps.Clone(d.factors),
		nextToken: d.nextToken,
	}
	for k, v := range d.claims {
		c.claims[k] = append([]claim(nil), v...)
	}
	return c
}

type Store struct {
	mu sync.Mutex
	d  *data
}

func NewStore() *Store { return &Store{d: newData()} }

func (s *Store) Do(_ context.Context, fn func(ports.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	working := s.d.clone()
	if err := fn(&tx{d: working}); err != nil {
		return err
	}
	s.d = working
	return nil
}

func (s *Store) Inspect(fn func(Snapshot)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(Snapshot{d: s.d})
}

type Snapshot struct{ d *data }

func (s Snapshot) Users() []core.User {
	out := make([]core.User, 0, len(s.d.users))
	for _, u := range s.d.users {
		out = append(out, u)
	}
	return out
}

func (s Snapshot) Sessions() int { return len(s.d.sessions) }

func (s Snapshot) Tokens() []core.RefreshToken {
	out := make([]core.RefreshToken, 0, len(s.d.tokens))
	for _, t := range s.d.tokens {
		out = append(out, t)
	}
	return out
}

func (s Snapshot) Flows() []core.FlowState {
	out := make([]core.FlowState, 0, len(s.d.flows))
	for _, f := range s.d.flows {
		out = append(out, f)
	}
	return out
}

type tx struct{ d *data }

func (t *tx) Users() ports.UserRepo { return userRepo{t.d} }

func (t *tx) Identities() ports.IdentityRepo { return identityRepo{t.d} }

func (t *tx) Sessions() ports.SessionRepo { return sessionRepo{t.d} }

func (t *tx) RefreshTokens() ports.RefreshTokenRepo { return tokenRepo{t.d} }

func (t *tx) Flows() ports.FlowRepo { return flowRepo{t.d} }

func (t *tx) OneTimeTokens() ports.OneTimeTokenRepo { return oneTimeRepo{t.d} }

func (s *Store) EnrollFactor(id core.UserID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.factors[id] = true
}

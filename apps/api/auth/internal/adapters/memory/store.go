package memory

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"context"
	"maps"
	"sync"
	"time"
)

type claim struct {
	method domain.Method
	at     time.Time
}

type data struct {
	users      map[domain.UserID]domain.User
	identities map[domain.IdentityID]domain.Identity
	sessions   map[domain.SessionID]domain.Session
	claims     map[domain.SessionID][]claim
	tokens     map[domain.TokenSeq]domain.RefreshToken
	flows      map[domain.FlowID]domain.FlowState
	flowOrder  []domain.FlowID
	oneTime    map[domain.TokenHash]domain.OneTimeToken
	factors    map[domain.UserID]bool
	nextToken  int64
}

func newData() *data {
	return &data{
		users: map[domain.UserID]domain.User{}, identities: map[domain.IdentityID]domain.Identity{},
		sessions: map[domain.SessionID]domain.Session{}, claims: map[domain.SessionID][]claim{},
		tokens: map[domain.TokenSeq]domain.RefreshToken{}, flows: map[domain.FlowID]domain.FlowState{},
		oneTime: map[domain.TokenHash]domain.OneTimeToken{}, factors: map[domain.UserID]bool{},
	}
}

func (d *data) clone() *data {
	c := &data{
		users: maps.Clone(d.users), identities: maps.Clone(d.identities), sessions: maps.Clone(d.sessions),
		claims: make(map[domain.SessionID][]claim, len(d.claims)), tokens: maps.Clone(d.tokens), flows: maps.Clone(d.flows),
		flowOrder: append([]domain.FlowID(nil), d.flowOrder...), oneTime: maps.Clone(d.oneTime), factors: maps.Clone(d.factors),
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

func (s Snapshot) Users() []domain.User {
	out := make([]domain.User, 0, len(s.d.users))
	for _, u := range s.d.users {
		out = append(out, u)
	}
	return out
}

func (s Snapshot) Sessions() int { return len(s.d.sessions) }

func (s Snapshot) Tokens() []domain.RefreshToken {
	out := make([]domain.RefreshToken, 0, len(s.d.tokens))
	for _, t := range s.d.tokens {
		out = append(out, t)
	}
	return out
}

func (s Snapshot) Flows() []domain.FlowState {
	out := make([]domain.FlowState, 0, len(s.d.flows))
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

func (s *Store) EnrollFactor(id domain.UserID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.factors[id] = true
}

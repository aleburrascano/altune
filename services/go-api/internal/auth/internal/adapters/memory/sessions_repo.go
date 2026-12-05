package memory

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
	"time"
)

type sessionRepo struct{ d *data }

func (r sessionRepo) Create(_ context.Context, session domain.Session) error {
	r.d.sessions[session.ID] = session
	return nil
}

func (r sessionRepo) ByID(_ context.Context, id domain.SessionID) (domain.Session, error) {
	if s, ok := r.d.sessions[id]; ok {
		return s, nil
	}
	return domain.Session{}, domain.ErrNotFound
}

func (r sessionRepo) Touch(_ context.Context, id domain.SessionID, at time.Time, userAgent, ip string) error {
	s, ok := r.d.sessions[id]
	if !ok {
		return domain.ErrNotFound
	}
	s.RefreshedAt, s.UserAgent, s.IP, s.UpdatedAt = &at, userAgent, ip, at
	r.d.sessions[id] = s
	return nil
}

func (r sessionRepo) remove(id domain.SessionID) {
	delete(r.d.sessions, id)
	delete(r.d.claims, id)
	for key, t := range r.d.tokens {
		if t.SessionID == id {
			delete(r.d.tokens, key)
		}
	}
}

func (r sessionRepo) Delete(_ context.Context, id domain.SessionID) error {
	r.remove(id)
	return nil
}

func (r sessionRepo) DeleteForUser(_ context.Context, user domain.UserID) error {
	for id, s := range r.d.sessions {
		if s.UserID == user {
			r.remove(id)
		}
	}
	return nil
}

func (r sessionRepo) DeleteOthers(_ context.Context, user domain.UserID, keep domain.SessionID) error {
	for id, s := range r.d.sessions {
		if s.UserID == user && id != keep {
			r.remove(id)
		}
	}
	return nil
}

func (r sessionRepo) AddClaim(_ context.Context, id domain.SessionID, method domain.Method, at time.Time) error {
	claims := r.d.claims[id]
	for i, c := range claims {
		if c.method == method {
			claims[i].at = at
			return nil
		}
	}
	r.d.claims[id] = append(claims, claim{method: method, at: at})
	return nil
}

func (r sessionRepo) Claims(_ context.Context, id domain.SessionID) ([]domain.MethodClaim, error) {
	var out []domain.MethodClaim
	for _, c := range r.d.claims[id] {
		out = append(out, domain.MethodClaim{Method: c.method, UpdatedAt: c.at})
	}
	return out, nil
}

package memory

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
	"time"
)

type tokenRepo struct{ d *data }

func (r tokenRepo) Create(_ context.Context, token domain.RefreshToken) error {
	r.d.nextToken++
	token.ID = domain.TokenSeq(r.d.nextToken)
	r.d.tokens[token.ID] = token
	return nil
}

func (r tokenRepo) Lock(_ context.Context, value domain.Token) (domain.RefreshToken, error) {
	for _, t := range r.d.tokens {
		if t.Token == value {
			return t, nil
		}
	}
	return domain.RefreshToken{}, domain.ErrNotFound
}

func (r tokenRepo) Active(_ context.Context, session domain.SessionID) (domain.RefreshToken, error) {
	var best domain.RefreshToken
	for _, t := range r.d.tokens {
		if t.SessionID == session && !t.Revoked && t.ID > best.ID {
			best = t
		}
	}
	if best.ID == 0 {
		return best, domain.ErrNotFound
	}
	return best, nil
}

func (r tokenRepo) Revoke(_ context.Context, id domain.TokenSeq, at time.Time) error {
	t, ok := r.d.tokens[id]
	if !ok {
		return domain.ErrNotFound
	}
	t.Revoked, t.UpdatedAt = true, at
	r.d.tokens[id] = t
	return nil
}

func (r tokenRepo) RevokeSession(_ context.Context, session domain.SessionID) error {
	for id, t := range r.d.tokens {
		if t.SessionID == session && !t.Revoked {
			t.Revoked = true
			r.d.tokens[id] = t
		}
	}
	return nil
}

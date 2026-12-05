package memory

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
)

type oneTimeRepo struct{ d *data }

func (r oneTimeRepo) Replace(_ context.Context, token domain.OneTimeToken) error {
	for hash, t := range r.d.oneTime {
		if t.UserID == token.UserID && t.Kind == token.Kind {
			delete(r.d.oneTime, hash)
		}
	}
	r.d.oneTime[token.Hash] = token
	return nil
}

func (r oneTimeRepo) ByHash(_ context.Context, kind domain.OneTimeKind, hash domain.TokenHash) (domain.OneTimeToken, error) {
	if t, ok := r.d.oneTime[hash]; ok && t.Kind == kind {
		return t, nil
	}
	return domain.OneTimeToken{}, domain.ErrNotFound
}

func (r oneTimeRepo) ClearForUser(_ context.Context, user domain.UserID) error {
	for hash, t := range r.d.oneTime {
		if t.UserID == user {
			delete(r.d.oneTime, hash)
		}
	}
	return nil
}

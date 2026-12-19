package memory

import (
	"altune/api/auth/internal/core"
	"context"
)

type userRepo struct{ d *data }

func (r userRepo) ByEmail(_ context.Context, aud core.Audience, email core.Email) (core.User, error) {
	for _, u := range r.d.users {
		if u.Email == email && u.Aud == aud && !u.IsSSO {
			return u, nil
		}
	}
	return core.User{}, core.ErrNotFound
}

func (r userRepo) ByID(_ context.Context, id core.UserID) (core.User, error) {
	if u, ok := r.d.users[id]; ok {
		return u, nil
	}
	return core.User{}, core.ErrNotFound
}

func (r userRepo) ByEmailIdentity(ctx context.Context, aud core.Audience, email core.Email) (core.User, error) {
	for _, identity := range r.d.identities {
		if identity.Email != email {
			continue
		}
		if u, ok := r.d.users[identity.UserID]; ok && u.Aud == aud {
			return u, nil
		}
	}
	return r.ByEmail(ctx, aud, email)
}

func (r userRepo) Create(_ context.Context, user core.User) error {
	for _, u := range r.d.users {
		if u.Email == user.Email && !u.IsSSO {
			return core.ErrConflict
		}
	}
	r.d.users[user.ID] = user
	return nil
}

func (r userRepo) Save(_ context.Context, user core.User) error {
	if _, ok := r.d.users[user.ID]; !ok {
		return core.ErrNotFound
	}
	user.Identities = nil
	r.d.users[user.ID] = user
	return nil
}

func (r userRepo) HasVerifiedFactor(_ context.Context, id core.UserID) (bool, error) {
	return r.d.factors[id], nil
}

package memory

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
)

type userRepo struct{ d *data }

func (r userRepo) ByEmail(_ context.Context, aud domain.Audience, email domain.Email) (domain.User, error) {
	for _, u := range r.d.users {
		if u.Email == email && u.Aud == aud && !u.IsSSO {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

func (r userRepo) ByID(_ context.Context, id domain.UserID) (domain.User, error) {
	if u, ok := r.d.users[id]; ok {
		return u, nil
	}
	return domain.User{}, domain.ErrNotFound
}

func (r userRepo) ByEmailIdentity(ctx context.Context, aud domain.Audience, email domain.Email) (domain.User, error) {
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

func (r userRepo) Create(_ context.Context, user domain.User) error {
	for _, u := range r.d.users {
		if u.Email == user.Email && !u.IsSSO {
			return domain.ErrConflict
		}
	}
	r.d.users[user.ID] = user
	return nil
}

func (r userRepo) Save(_ context.Context, user domain.User) error {
	if _, ok := r.d.users[user.ID]; !ok {
		return domain.ErrNotFound
	}
	user.Identities = nil
	r.d.users[user.ID] = user
	return nil
}

func (r userRepo) HasVerifiedFactor(_ context.Context, id domain.UserID) (bool, error) {
	return r.d.factors[id], nil
}

func (s *Store) EnrollFactor(id domain.UserID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.factors[id] = true
}

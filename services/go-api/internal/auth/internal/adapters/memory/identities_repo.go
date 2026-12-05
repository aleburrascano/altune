package memory

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
)

type identityRepo struct{ d *data }

func (r identityRepo) ByUser(_ context.Context, id domain.UserID) ([]domain.Identity, error) {
	var out []domain.Identity
	for _, i := range r.d.identities {
		if i.UserID == id {
			out = append(out, i)
		}
	}
	return out, nil
}

func (r identityRepo) ByProvider(_ context.Context, provider domain.Provider, providerID domain.ProviderSubject) (domain.Identity, error) {
	for _, i := range r.d.identities {
		if i.Provider == provider && i.ProviderID == providerID {
			return i, nil
		}
	}
	return domain.Identity{}, domain.ErrNotFound
}

func (r identityRepo) Create(_ context.Context, identity domain.Identity) error {
	r.d.identities[identity.ID] = identity
	return nil
}

func (r identityRepo) Save(_ context.Context, identity domain.Identity) error {
	if _, ok := r.d.identities[identity.ID]; !ok {
		return domain.ErrNotFound
	}
	r.d.identities[identity.ID] = identity
	return nil
}

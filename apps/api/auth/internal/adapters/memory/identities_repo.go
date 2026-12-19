package memory

import (
	"altune/api/auth/internal/core"
	"context"
)

type identityRepo struct{ d *data }

func (r identityRepo) ByUser(_ context.Context, id core.UserID) ([]core.Identity, error) {
	var out []core.Identity
	for _, i := range r.d.identities {
		if i.UserID == id {
			out = append(out, i)
		}
	}
	return out, nil
}

func (r identityRepo) ByProvider(_ context.Context, provider core.Provider, providerID core.ProviderSubject) (core.Identity, error) {
	for _, i := range r.d.identities {
		if i.Provider == provider && i.ProviderID == providerID {
			return i, nil
		}
	}
	return core.Identity{}, core.ErrNotFound
}

func (r identityRepo) Create(_ context.Context, identity core.Identity) error {
	r.d.identities[identity.ID] = identity
	return nil
}

func (r identityRepo) Save(_ context.Context, identity core.Identity) error {
	if _, ok := r.d.identities[identity.ID]; !ok {
		return core.ErrNotFound
	}
	r.d.identities[identity.ID] = identity
	return nil
}

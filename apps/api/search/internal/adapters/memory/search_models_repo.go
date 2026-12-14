package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

var _ ports.ModelRegistry = (*ModelRegistry)(nil)

type ModelRegistry struct {
	mu       sync.Mutex
	versions []storedModel
	live     map[domain.ModelKind]domain.ModelID
	pinned   map[domain.ModelKind]bool
	Err      error
}

type storedModel struct {
	kind      domain.ModelKind
	document  []byte
	hash      string
	createdBy string
	reason    string
	createdAt time.Time
}

func (r *ModelRegistry) Live(_ context.Context, kind domain.ModelKind) (domain.ModelVersion, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return domain.ModelVersion{}, false, r.Err
	}
	if !kind.Valid() {
		return domain.ModelVersion{}, false, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	id, ok := r.live[kind]
	if !ok {
		return domain.ModelVersion{}, false, nil
	}
	return domain.ModelVersion{ID: id, Document: slices.Clone(r.versions[id-1].document), Pinned: r.pinned[kind]}, true, nil
}

func (r *ModelRegistry) Unpin(_ context.Context, kind domain.ModelKind, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if reason == "" {
		return domain.ErrModelInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return r.Err
	}
	delete(r.pinned, kind)
	return nil
}

func (r *ModelRegistry) Recent(_ context.Context, kind domain.ModelKind, limit int) ([]domain.ModelVersion, error) {
	if !kind.Valid() {
		return nil, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if err := domain.ValidateListingLimit(limit); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	var recent []domain.ModelVersion
	for i := len(r.versions) - 1; i >= 0 && len(recent) < limit; i-- {
		if r.versions[i].kind == kind {
			recent = append(recent, domain.ModelVersion{ID: domain.ModelID(i + 1), Document: slices.Clone(r.versions[i].document)})
		}
	}
	return recent, nil
}

func (r *ModelRegistry) Publish(_ context.Context, kind domain.ModelKind, document []byte, hash, createdBy, reason string) (domain.ModelID, error) {
	if err := domain.ValidateModelPublication(kind, document, hash, createdBy, reason); err != nil {
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return 0, r.Err
	}
	if r.pinned[kind] {
		return 0, fmt.Errorf("%w: %s", domain.ErrModelPinned, kind)
	}
	r.versions = append(r.versions, storedModel{kind: kind, document: slices.Clone(document), hash: hash, createdBy: createdBy, reason: reason, createdAt: clock.Now()})
	id := domain.ModelID(len(r.versions))
	r.pointLocked(kind, id)
	return id, nil
}

func (r *ModelRegistry) Point(_ context.Context, kind domain.ModelKind, id domain.ModelID, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if reason == "" {
		return domain.ErrModelInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return r.Err
	}
	if id < 1 || id > domain.ModelID(len(r.versions)) || r.versions[id-1].kind != kind {
		return fmt.Errorf("%w: %s %d", domain.ErrModelNotFound, kind, id)
	}
	r.pointLocked(kind, id)
	if r.pinned == nil {
		r.pinned = make(map[domain.ModelKind]bool)
	}
	r.pinned[kind] = true
	return nil
}

func (r *ModelRegistry) List(_ context.Context, kind domain.ModelKind, limit int) ([]domain.ModelListing, error) {
	if !kind.Valid() {
		return nil, fmt.Errorf("%w: %q", domain.ErrModelKindUnknown, string(kind))
	}
	if err := domain.ValidateListingLimit(limit); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	var listing []domain.ModelListing
	for i := len(r.versions) - 1; i >= 0 && len(listing) < limit; i-- {
		v := r.versions[i]
		if v.kind != kind {
			continue
		}
		id := domain.ModelID(i + 1)
		listing = append(listing, domain.ModelListing{ID: id, CreatedAt: v.createdAt, CreatedBy: v.createdBy, Reason: v.reason, TrainingDataHash: v.hash, Live: r.live[kind] == id, Pinned: r.live[kind] == id && r.pinned[kind]})
	}
	return listing, nil
}

func (r *ModelRegistry) pointLocked(kind domain.ModelKind, id domain.ModelID) {
	if r.live == nil {
		r.live = make(map[domain.ModelKind]domain.ModelID)
	}
	r.live[kind] = id
}

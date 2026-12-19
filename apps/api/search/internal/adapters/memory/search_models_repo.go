package memory

import (
	"altune/api/search/internal/core"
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
	live     map[core.ModelKind]core.ModelID
	pinned   map[core.ModelKind]bool
	Err      error
}

type storedModel struct {
	kind      core.ModelKind
	document  []byte
	hash      string
	createdBy string
	reason    string
	createdAt time.Time
}

func (r *ModelRegistry) Live(_ context.Context, kind core.ModelKind) (core.ModelVersion, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return core.ModelVersion{}, false, r.Err
	}
	if !kind.Valid() {
		return core.ModelVersion{}, false, fmt.Errorf("%w: %q", core.ErrModelKindUnknown, string(kind))
	}
	id, ok := r.live[kind]
	if !ok {
		return core.ModelVersion{}, false, nil
	}
	return core.ModelVersion{ID: id, Document: slices.Clone(r.versions[id-1].document), Pinned: r.pinned[kind]}, true, nil
}

func (r *ModelRegistry) Unpin(_ context.Context, kind core.ModelKind, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", core.ErrModelKindUnknown, string(kind))
	}
	if reason == "" {
		return core.ErrModelInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return r.Err
	}
	delete(r.pinned, kind)
	return nil
}

func (r *ModelRegistry) Versions(_ context.Context, kind core.ModelKind) ([]core.ModelVersion, error) {
	if !kind.Valid() {
		return nil, fmt.Errorf("%w: %q", core.ErrModelKindUnknown, string(kind))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	var recent []core.ModelVersion
	for i := len(r.versions) - 1; i >= 0; i-- {
		if r.versions[i].kind == kind {
			recent = append(recent, core.ModelVersion{ID: core.ModelID(i + 1), Document: slices.Clone(r.versions[i].document)})
		}
	}
	return recent, nil
}

func (r *ModelRegistry) Publish(_ context.Context, kind core.ModelKind, document []byte, hash, createdBy, reason string) (core.ModelID, error) {
	if err := core.ValidateModelPublication(kind, document, hash, createdBy, reason); err != nil {
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return 0, r.Err
	}
	if r.pinned[kind] {
		return 0, fmt.Errorf("%w: %s", core.ErrModelPinned, kind)
	}
	r.versions = append(r.versions, storedModel{kind: kind, document: slices.Clone(document), hash: hash, createdBy: createdBy, reason: reason, createdAt: clock.Now()})
	id := core.ModelID(len(r.versions))
	r.pointLocked(kind, id)
	return id, nil
}

func (r *ModelRegistry) Point(_ context.Context, kind core.ModelKind, id core.ModelID, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", core.ErrModelKindUnknown, string(kind))
	}
	if reason == "" {
		return core.ErrModelInvalid
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return r.Err
	}
	if id < 1 || id > core.ModelID(len(r.versions)) || r.versions[id-1].kind != kind {
		return fmt.Errorf("%w: %s %d", core.ErrModelNotFound, kind, id)
	}
	r.pointLocked(kind, id)
	if r.pinned == nil {
		r.pinned = make(map[core.ModelKind]bool)
	}
	r.pinned[kind] = true
	return nil
}

func (r *ModelRegistry) List(_ context.Context, kind core.ModelKind, limit int) ([]core.ModelListing, error) {
	if !kind.Valid() {
		return nil, fmt.Errorf("%w: %q", core.ErrModelKindUnknown, string(kind))
	}
	if err := core.ValidateListingLimit(limit); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	var listing []core.ModelListing
	for i := len(r.versions) - 1; i >= 0 && len(listing) < limit; i-- {
		v := r.versions[i]
		if v.kind != kind {
			continue
		}
		id := core.ModelID(i + 1)
		listing = append(listing, core.ModelListing{ID: id, CreatedAt: v.createdAt, CreatedBy: v.createdBy, Reason: v.reason, TrainingDataHash: v.hash, Live: r.live[kind] == id, Pinned: r.live[kind] == id && r.pinned[kind]})
	}
	return listing, nil
}

func (r *ModelRegistry) pointLocked(kind core.ModelKind, id core.ModelID) {
	if r.live == nil {
		r.live = make(map[core.ModelKind]core.ModelID)
	}
	r.live[kind] = id
}

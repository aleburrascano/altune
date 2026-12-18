package memory

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"bytes"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

var _ ports.QueueStateRepository = (*QueueStateRepo)(nil)

type QueueStateRepo struct {
	mu     sync.Mutex
	now    clock.Func
	states map[uuid.UUID]*domain.QueueState
	erased map[uuid.UUID]time.Time
}

const erasureSaveGrace = 3 * time.Second

func NewQueueStateRepo(now clock.Func) *QueueStateRepo {
	return &QueueStateRepo{now: now, states: map[uuid.UUID]*domain.QueueState{}, erased: map[uuid.UUID]time.Time{}}
}

func (r *QueueStateRepo) Seed(state *domain.QueueState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *state
	r.states[state.UserId.UUID()] = &copied
}

func (r *QueueStateRepo) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.states)
}

func (r *QueueStateRepo) UserIds() []ids.UserId {
	r.mu.Lock()
	defer r.mu.Unlock()
	owners := make([]ids.UserId, 0, len(r.states))
	for id := range r.states {
		owners = append(owners, ids.NewUserId(id))
	}
	return owners
}

func (r *QueueStateRepo) Upsert(_ context.Context, state *domain.QueueState) error {
	if err := state.Validate(); err != nil {
		return fmt.Errorf("refuse invalid queue state: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if stored, ok := r.states[state.UserId.UUID()]; ok && stored.UpdatedAt.After(state.UpdatedAt) {
		return domain.ErrStaleQueueWrite
	}
	if erasedAt, ok := r.erased[state.UserId.UUID()]; ok && !erasedAt.Add(erasureSaveGrace).Before(state.UpdatedAt) {
		return domain.ErrStaleQueueWrite
	}
	copied := *state
	r.states[state.UserId.UUID()] = &copied
	return nil
}

func (r *QueueStateRepo) UpdatePosition(_ context.Context, position *domain.QueuePosition) error {
	if err := position.Validate(); err != nil {
		return fmt.Errorf("refuse invalid queue position: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	stored := r.states[position.UserId.UUID()]
	if stored == nil || position.CurrentIdx >= len(stored.TrackIds) || stored.TrackIds[position.CurrentIdx] != position.CurrentTrackId {
		return domain.ErrQueuePositionMismatch
	}
	if stored.UpdatedAt.After(position.UpdatedAt) {
		return domain.ErrStaleQueueWrite
	}
	next := *stored
	next.CurrentIdx = position.CurrentIdx
	next.PositionMs = position.PositionMs
	next.UpdatedAt = position.UpdatedAt
	r.states[position.UserId.UUID()] = &next
	return nil
}

func (r *QueueStateRepo) GetForUser(_ context.Context, userId ids.UserId) (*domain.QueueState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[userId.UUID()]
	if !ok {
		return nil, domain.ErrQueueStateNotFound
	}
	copied := *state
	return &copied, nil
}

func (r *QueueStateRepo) EraseForUser(ctx context.Context, userId ids.UserId) error {
	return r.EraseForUsers(ctx, []ids.UserId{userId})
}

func (r *QueueStateRepo) EraseForUsers(_ context.Context, userIds []ids.UserId) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	erasedAt := r.now()
	for _, userId := range userIds {
		delete(r.states, userId.UUID())
		r.erased[userId.UUID()] = erasedAt
	}
	return nil
}

func (r *QueueStateRepo) ownersAfter(after ids.UserId) []ids.UserId {
	r.mu.Lock()
	defer r.mu.Unlock()
	start := after.UUID()
	var owners []ids.UserId
	for id := range r.states {
		if bytes.Compare(id[:], start[:]) > 0 {
			owners = append(owners, ids.NewUserId(id))
		}
	}
	slices.SortFunc(owners, func(a, b ids.UserId) int {
		ka, kb := a.UUID(), b.UUID()
		return bytes.Compare(ka[:], kb[:])
	})
	return owners
}

var _ ports.DeletedUserDataLister = (*DeletedIdentityRepo)(nil)

type DeletedIdentityRepo struct {
	queues *QueueStateRepo
	mu     sync.Mutex
	live   map[uuid.UUID]struct{}
}

func NewDeletedIdentityRepo(queues *QueueStateRepo) *DeletedIdentityRepo {
	return &DeletedIdentityRepo{queues: queues, live: map[uuid.UUID]struct{}{}}
}

func (r *DeletedIdentityRepo) Register(userId ids.UserId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.live[userId.UUID()] = struct{}{}
}

func (r *DeletedIdentityRepo) Delete(userId ids.UserId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.live, userId.UUID())
}

func (r *DeletedIdentityRepo) ListOwnersWithoutIdentity(_ context.Context, after ids.UserId, window int) (ports.OwnerScanPage, error) {
	if window <= 0 {
		return ports.OwnerScanPage{}, fmt.Errorf("list owners without identity: window must be positive, got %d", window)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.live) == 0 {
		return ports.OwnerScanPage{Next: after, Done: true}, nil
	}
	owners := r.queues.ownersAfter(after)
	page := ports.OwnerScanPage{Next: after, Done: len(owners) < window}
	for _, owner := range owners[:min(window, len(owners))] {
		page.Next = owner
		if _, registered := r.live[owner.UUID()]; !registered {
			page.Orphaned = append(page.Orphaned, owner)
		}
	}
	return page, nil
}

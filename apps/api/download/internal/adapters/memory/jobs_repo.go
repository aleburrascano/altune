package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

type Queue struct {
	mu           sync.Mutex
	jobs         map[ids.TrackId]*job
	tracks       map[ids.TrackId]bool
	deleted      map[ids.TrackId]bool
	anyTrack     bool
	pendingUsers map[ids.TrackId]ids.UserId
	wake         chan<- struct{}
	now          clock.Func
	statuses     *Ledger
}

type job struct {
	userID      ids.UserId
	kind        core.JobKind
	availableAt time.Time
	leaseUntil  time.Time
	claimNumber core.ClaimNumber
	run         int
	leased      bool
	reenqueued  bool

	correlationID correlation.ID
}

var (
	_ ports.DownloadQueue    = (*Queue)(nil)
	_ ports.QueueDepthReader = (*Queue)(nil)
	_ ports.UpgradeJobQueue  = (*Queue)(nil)
)

func NewQueue(wake chan<- struct{}, now clock.Func, tracks ...ids.TrackId) *Queue {
	return &Queue{
		jobs:         make(map[ids.TrackId]*job),
		tracks:       trackSet(tracks),
		deleted:      make(map[ids.TrackId]bool),
		pendingUsers: make(map[ids.TrackId]ids.UserId),
		wake:         wake,
		now:          now,
	}
}

func NewQueueOfAnyTrack(wake chan<- struct{}, now clock.Func) *Queue {
	q := NewQueue(wake, now)
	q.anyTrack = true
	return q
}

func (q *Queue) ReadStatusesFrom(ledger *Ledger) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.statuses = ledger
}

func (q *Queue) AddTrack(trackID ids.TrackId) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.tracks[trackID] = true
}

func (q *Queue) knows(trackID ids.TrackId) bool {
	return !q.deleted[trackID] && (q.anyTrack || q.tracks[trackID]) && q.inLedger(trackID)
}

func (q *Queue) inLedger(trackID ids.TrackId) bool {
	if q.statuses == nil {
		return true
	}
	_, known := q.statuses.Track(trackID)
	return known
}

func (q *Queue) forgetDeletedTracks() {
	for trackID := range q.jobs {
		if !q.inLedger(trackID) {
			q.deleted[trackID] = true
			delete(q.jobs, trackID)
		}
	}
}

func (q *Queue) RememberUser(trackID ids.TrackId, userID ids.UserId) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if j, ok := q.jobs[trackID]; ok {
		j.userID = userID
		return
	}
	q.pendingUsers[trackID] = userID
}

func (q *Queue) DeleteTrack(trackID ids.TrackId) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.deleted[trackID] = true
	delete(q.jobs, trackID)
}

func (q *Queue) Enqueue(ctx context.Context, trackID ids.TrackId, kind core.JobKind, delay time.Duration) error {
	q.mu.Lock()
	if !q.knows(trackID) {
		q.mu.Unlock()
		return fmt.Errorf("enqueue acquisition job: track %s: %w", trackID, core.ErrTrackMissing)
	}
	if !isJobKind(kind) {
		q.mu.Unlock()
		return fmt.Errorf("enqueue acquisition job: track %s: %w", trackID, refusedRow("unknown job kind "+string(kind)))
	}
	if existing, queued := q.jobs[trackID]; queued && kind == core.JobKindUpgrade && existing.kind != core.JobKindUpgrade {
		q.mu.Unlock()
		return core.ErrJobKindConflict
	}
	j := q.jobOrNew(trackID)
	request := jobRequest{kind: kind, availableAt: q.now().Add(delay), correlationID: logging.CorrelationIDOrNew(ctx)}
	if held, err := q.enqueueLive(j, request); held {
		return err
	}
	j.requeue(request)
	q.mu.Unlock()
	notifyWake(q.wake)
	return nil
}

func isJobKind(kind core.JobKind) bool {
	return kind == core.JobKindAcquire || kind == core.JobKindReplace || kind == core.JobKindUpgrade
}

func (q *Queue) EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind core.JobKind) (map[ids.TrackId]error, error) {
	refused := map[ids.TrackId]error{}
	for _, trackID := range trackIDs {
		if err := q.Enqueue(ctx, trackID, kind, 0); err != nil {
			refused[trackID] = err
		}
	}
	return refused, nil
}

type jobRequest struct {
	kind          core.JobKind
	availableAt   time.Time
	correlationID correlation.ID
}

func (j *job) requeue(request jobRequest) {
	if j.leased {
		j.claimNumber++
	}
	j.kind, j.availableAt, j.correlationID = request.kind, request.availableAt, request.correlationID
	j.leased, j.reenqueued, j.run = false, false, 0
}

func (q *Queue) jobOrNew(trackID ids.TrackId) *job {
	j, ok := q.jobs[trackID]
	if ok {
		return j
	}
	j = &job{}
	if userID, pending := q.pendingUsers[trackID]; pending {
		j.userID = userID
		delete(q.pendingUsers, trackID)
	}
	q.jobs[trackID] = j
	return j
}

func (q *Queue) enqueueLive(j *job, request jobRequest) (held bool, err error) {
	if !j.leased || !q.now().Before(j.leaseUntil) {
		return false, nil
	}
	running := j.kind
	if running == core.JobKindUpgrade && request.kind != core.JobKindUpgrade {
		return false, nil
	}
	if running != request.kind {
		q.mu.Unlock()
		return true, core.ErrJobKindConflict
	}
	j.reenqueued = true
	j.run = 0
	j.correlationID = request.correlationID
	j.availableAt = request.availableAt
	q.mu.Unlock()
	notifyWake(q.wake)
	return true, nil
}

func (q *Queue) Claim(_ context.Context, lease time.Duration) (core.Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.claimMatching(lease, isUserJob)
}

func (q *Queue) ClaimUpgrade(_ context.Context, lease time.Duration) (core.Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, userJob := q.findClaimable(q.now(), isUserJob); userJob != nil {
		return core.Job{}, core.ErrNoJobAvailable
	}
	return q.claimMatching(lease, isUpgradeJob)
}

func isUserJob(j *job) bool { return j.kind != core.JobKindUpgrade }

func isUpgradeJob(j *job) bool { return j.kind == core.JobKindUpgrade }

func (q *Queue) claimMatching(lease time.Duration, match func(*job) bool) (core.Job, error) {
	q.forgetDeletedTracks()
	now := q.now()
	bestID, best := q.findClaimable(now, match)
	if best == nil {
		return core.Job{}, core.ErrNoJobAvailable
	}
	best.leased = true
	best.leaseUntil = now.Add(lease)
	best.claimNumber++
	best.run++
	best.reenqueued = false
	return core.Job{
		TrackID: bestID, UserID: best.userID, Kind: best.kind, Run: best.run, ClaimNumber: best.claimNumber,
		Waited: max(now.Sub(best.availableAt), 0), CorrelationID: best.correlationID,
	}, nil
}

func (q *Queue) PendingDepth(_ context.Context) (int, time.Duration, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	now := q.now()
	pending := 0
	var oldest time.Time
	for _, j := range q.jobs {
		if isUpgradeJob(j) || (j.leased && now.Before(j.leaseUntil)) {
			continue
		}
		pending++
		if !now.Before(j.availableAt) && (oldest.IsZero() || j.availableAt.Before(oldest)) {
			oldest = j.availableAt
		}
	}
	if oldest.IsZero() {
		return pending, 0, nil
	}
	return pending, now.Sub(oldest), nil
}

func (q *Queue) findClaimable(now time.Time, match func(*job) bool) (ids.TrackId, *job) {
	var bestID ids.TrackId
	var best *job
	for id, j := range q.jobs {
		if !match(j) {
			continue
		}
		if j.leased && now.Before(j.leaseUntil) {
			continue
		}
		if now.Before(j.availableAt) {
			continue
		}
		if best == nil || q.claimsBefore(now, j, best) {
			best, bestID = j, id
		}
	}
	return bestID, best
}

func (q *Queue) claimsBefore(now time.Time, candidate, best *job) bool {
	byLiveLeases := cmp.Compare(q.liveLeases(now, candidate.userID), q.liveLeases(now, best.userID))
	return cmp.Or(byLiveLeases, candidate.availableAt.Compare(best.availableAt)) == -1
}

func (q *Queue) liveLeases(now time.Time, userID ids.UserId) int {
	live := 0
	for _, j := range q.jobs {
		if j.userID == userID && j.leased && now.Before(j.leaseUntil) {
			live++
		}
	}
	return live
}

func (q *Queue) Heartbeat(_ context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, lease time.Duration) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	j, ok := q.jobs[trackID]
	if !ok {
		return core.ErrLeaseLost
	}
	now := q.now()
	if !j.leased || j.claimNumber != claimNumber || !now.Before(j.leaseUntil) {
		return core.ErrLeaseLost
	}
	j.leaseUntil = now.Add(lease)
	return nil
}

func (q *Queue) VerifyLease(_ context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	j, ok := q.jobs[trackID]
	if !ok || !j.leased || j.claimNumber != claimNumber || !q.now().Before(j.leaseUntil) {
		return core.ErrLeaseLost
	}
	return nil
}

func (q *Queue) Release(_ context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	j, ok := q.jobs[trackID]
	if !ok {
		return fmt.Errorf("release acquisition job for track %s: %w", trackID, core.ErrLeaseLost)
	}
	if j.claimNumber != claimNumber {
		return core.ErrLeaseLost
	}
	j.leased = false
	j.availableAt = q.now().Add(delay)
	j.reenqueued = false
	return nil
}

func (q *Queue) Settle(_ context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	j, ok := q.jobs[trackID]
	switch {
	case !q.knows(trackID):
		return fmt.Errorf("settle acquisition job for track %s: %w", trackID, core.ErrLeaseLost)
	case !ok:
		return nil
	}
	if j.claimNumber != claimNumber {
		return core.ErrLeaseLost
	}
	if !q.runsAgainAfterSettle(j, trackID) {
		delete(q.jobs, trackID)
		return nil
	}
	if !j.reenqueued {
		j.availableAt = q.now()
	}
	j.leased = false
	j.reenqueued = false
	return nil
}

func (q *Queue) runsAgainAfterSettle(j *job, trackID ids.TrackId) bool {
	if q.statuses == nil {
		return j.reenqueued
	}
	track, _ := q.statuses.Track(trackID)
	return slices.Contains(q.statuses.Claimable(), track.Status)
}

type pendingTrack struct {
	track     core.UnqueuedTrack
	startedAt time.Time
	failed    bool
}

type UnqueuedTracks struct {
	queue   *Queue
	mu      sync.Mutex
	pending []pendingTrack
}

var _ ports.UnqueuedTrackFinder = (*UnqueuedTracks)(nil)

func NewUnqueuedTracks(queue *Queue) *UnqueuedTracks {
	return &UnqueuedTracks{queue: queue}
}

func (u *UnqueuedTracks) AddPending(trackID ids.TrackId, userID ids.UserId, startedAt time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.queue.AddTrack(trackID)
	u.pending = append(u.pending, pendingTrack{track: core.UnqueuedTrack{TrackID: trackID, UserID: userID}, startedAt: startedAt})
}

func (u *UnqueuedTracks) AddFailed(trackID ids.TrackId, userID ids.UserId, startedAt time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.queue.AddTrack(trackID)
	u.pending = append(u.pending, pendingTrack{track: core.UnqueuedTrack{TrackID: trackID, UserID: userID}, startedAt: startedAt, failed: true})
}

func (u *UnqueuedTracks) FindUnqueued(_ context.Context, startedBefore time.Time, limit int) ([]core.UnqueuedTrack, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	var found []core.UnqueuedTrack
	for _, p := range u.pending {
		if len(found) == limit {
			break
		}
		if !p.failed && p.startedAt.Before(startedBefore) && !u.queue.holds(p.track.TrackID) {
			found = append(found, p.track)
		}
	}
	return found, nil
}

func (q *Queue) holds(trackID ids.TrackId) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	_, ok := q.jobs[trackID]
	return ok
}

func notifyWake(wake chan<- struct{}) {
	select {
	case wake <- struct{}{}:
	default:
	}
}

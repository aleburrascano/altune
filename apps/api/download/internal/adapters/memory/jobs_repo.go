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
	faultStreak int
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
	refused, err := q.enqueue(ctx, []ids.TrackId{trackID}, kind, delay)
	if err != nil {
		return err
	}
	return refused[trackID]
}

func (q *Queue) EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind core.JobKind) (map[ids.TrackId]error, error) {
	return q.enqueue(ctx, trackIDs, kind, 0)
}

func (q *Queue) enqueue(ctx context.Context, trackIDs []ids.TrackId, kind core.JobKind, delay time.Duration) (map[ids.TrackId]error, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	refused := map[ids.TrackId]error{}
	var accepted []ids.TrackId
	for _, trackID := range trackIDs {
		queues, err := q.admit(trackID, kind)
		if err != nil {
			refused[trackID] = err
		}
		if queues && !slices.Contains(accepted, trackID) {
			accepted = append(accepted, trackID)
		}
	}
	if len(accepted) == 0 {
		return refused, nil
	}
	if err := q.requeueTracks(ctx, accepted); err != nil {
		return nil, err
	}
	request := jobRequest{kind: kind, availableAt: q.now().Add(delay), correlationID: logging.CorrelationIDOrNew(ctx)}
	for _, trackID := range accepted {
		j := q.jobOrNew(trackID)
		if !q.enqueueLive(j, request) {
			j.requeue(request)
		}
	}
	notifyWake(q.wake)
	return refused, nil
}

func (q *Queue) admit(trackID ids.TrackId, kind core.JobKind) (queues bool, refused error) {
	existing, queued := q.jobs[trackID]
	switch {
	case !q.knows(trackID):
		return false, fmt.Errorf("enqueue acquisition job: track %s: %w", trackID, core.ErrTrackMissing)
	case !isJobKind(kind):
		return false, fmt.Errorf("enqueue acquisition job: track %s: %w", trackID, refusedRow("unknown job kind "+string(kind)))
	case q.needsNoAcquire(trackID, kind):
		return false, nil
	case q.cannotUpgrade(trackID, kind):
		return false, refusedUpgrade(existing)
	case queued && q.conflicts(existing, kind):
		return false, core.ErrJobKindConflict
	}
	return true, nil
}

func (q *Queue) needsNoAcquire(trackID ids.TrackId, kind core.JobKind) bool {
	return kind == core.JobKindAcquire && q.hasStatusIn(trackID, q.upgradable())
}

func (q *Queue) upgradable() []core.TrackStatus {
	if q.statuses == nil {
		return nil
	}
	return q.statuses.Upgradable()
}

func (q *Queue) cannotUpgrade(trackID ids.TrackId, kind core.JobKind) bool {
	return kind == core.JobKindUpgrade && q.statuses != nil && !q.hasStatusIn(trackID, q.upgradable())
}

func refusedUpgrade(existing *job) error {
	if existing != nil && existing.kind == core.JobKindUpgrade {
		return nil
	}
	return core.ErrJobKindConflict
}

func (q *Queue) hasStatusIn(trackID ids.TrackId, statuses []core.TrackStatus) bool {
	if q.statuses == nil {
		return false
	}
	track, _ := q.statuses.Track(trackID)
	return slices.Contains(statuses, track.Status)
}

func (q *Queue) conflicts(existing *job, kind core.JobKind) bool {
	if kind == core.JobKindUpgrade && existing.kind != core.JobKindUpgrade {
		return true
	}
	return q.leaseIsLive(existing) && existing.kind != core.JobKindUpgrade && existing.kind != kind
}

func (q *Queue) leaseIsLive(j *job) bool {
	return j.leased && q.now().Before(j.leaseUntil)
}

func (q *Queue) requeueTracks(ctx context.Context, trackIDs []ids.TrackId) error {
	if q.statuses == nil {
		return nil
	}
	if err := q.statuses.RequeueAll(ctx, trackIDs); err != nil {
		return fmt.Errorf("enqueue acquisition jobs: mark the tracks pending: %w", err)
	}
	return nil
}

func isJobKind(kind core.JobKind) bool {
	return kind == core.JobKindAcquire || kind == core.JobKindReplace || kind == core.JobKindUpgrade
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
	j.leased, j.reenqueued, j.run, j.faultStreak = false, false, 0, 0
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

func (q *Queue) enqueueLive(j *job, request jobRequest) bool {
	if !q.leaseIsLive(j) || j.kind != request.kind {
		return false
	}
	j.reenqueued = true
	j.run, j.faultStreak = 0, 0
	j.correlationID = request.correlationID
	j.availableAt = request.availableAt
	return true
}

func (q *Queue) Claim(_ context.Context, lease time.Duration) (core.Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.claimMatching(lease, q.isClaimableUserJob)
}

func (q *Queue) ClaimUpgrade(_ context.Context, lease time.Duration) (core.Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, userJob := q.findClaimable(q.now(), q.isClaimableUserJob); userJob != nil {
		return core.Job{}, core.ErrNoJobAvailable
	}
	return q.claimMatching(lease, isUpgradeJob)
}

func (q *Queue) isClaimableUserJob(trackID ids.TrackId, j *job) bool {
	if j.kind == core.JobKindUpgrade {
		return false
	}
	return q.statuses == nil || j.kind == core.JobKindReplace || q.hasStatusIn(trackID, q.statuses.Claimable())
}

func isUpgradeJob(_ ids.TrackId, j *job) bool { return j.kind == core.JobKindUpgrade }

func (q *Queue) claimMatching(lease time.Duration, match func(ids.TrackId, *job) bool) (core.Job, error) {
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
		TrackID: bestID, UserID: best.userID, Kind: best.kind, Run: best.run, FaultStreak: best.faultStreak, ClaimNumber: best.claimNumber,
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
	for trackID, j := range q.jobs {
		if !q.isClaimableUserJob(trackID, j) || q.leaseIsLive(j) {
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

func (q *Queue) runningOf(userID ids.UserId) []runningJob {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	if q.statuses == nil {
		return nil
	}
	var running []runningJob
	for trackID, j := range q.jobs {
		track, _ := q.statuses.Track(trackID)
		if track.UserId == userID && q.isClaimableUserJob(trackID, j) {
			running = append(running, runningJob{
				RunningJob:  core.RunningJob{TrackID: trackID, ClaimNumber: j.claimNumber},
				leased:      q.leaseIsLive(j),
				availableAt: j.availableAt,
			})
		}
	}
	return running
}

func (q *Queue) attemptOf(trackID ids.TrackId) (core.Attempt, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.forgetDeletedTracks()
	j, ok := q.jobs[trackID]
	if !ok {
		return core.Attempt{}, false
	}
	number, isRunning := j.claimNumber, q.isClaimableUserJob(trackID, j)
	if isRunning && !j.leased {
		number++
	}
	return core.Attempt{Number: number.AttemptNumber(), IsRunning: isRunning}, true
}

func (q *Queue) findClaimable(now time.Time, match func(ids.TrackId, *job) bool) (ids.TrackId, *job) {
	var bestID ids.TrackId
	var best *job
	for id, j := range q.jobs {
		if !match(id, j) {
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

func (q *Queue) Release(_ context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration, cause core.ReleaseCause) error {
	if _, known := cause.NextFaultStreak(0); !known {
		return fmt.Errorf("release acquisition job for track %s: %w", trackID, refusedRow("unknown release cause "+string(cause)))
	}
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
	streak, _ := cause.NextFaultStreak(j.faultStreak)
	j.leased = false
	j.availableAt = q.now().Add(delay)
	j.reenqueued = false
	j.faultStreak = streak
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
	j.leased = false
	j.reenqueued = false
	j.faultStreak = 0
	return nil
}

func (q *Queue) runsAgainAfterSettle(j *job, trackID ids.TrackId) bool {
	if q.statuses == nil {
		return j.reenqueued
	}
	return q.hasStatusIn(trackID, q.statuses.Claimable())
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

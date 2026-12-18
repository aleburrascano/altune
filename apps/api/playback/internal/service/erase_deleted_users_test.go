package service_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const (
	ownerScanWindow = 500
	maxRetryOwners  = 1000

	maxErasuresPerRun = 1000

	stallingRunBudget = time.Second
)

type silentCleaner struct{}

func (silentCleaner) ReapErasedStates(context.Context) (int64, error) { return 0, nil }

type silentSweepMetrics struct{}

func (silentSweepMetrics) SweepIdle()           {}
func (silentSweepMetrics) QueueStateErased(int) {}
func (silentSweepMetrics) OwnerScanTimedOut()   {}
func (silentSweepMetrics) RetryOwnerDropped()   {}

type identityStore struct {
	queue *memory.QueueStateRepo
	live  map[uuid.UUID]bool
	err   error
	scans []ids.UserId

	stallOnScan int
}

func newIdentityStore(queue *memory.QueueStateRepo) *identityStore {
	return &identityStore{queue: queue, live: map[uuid.UUID]bool{}}
}

func (s *identityStore) deleteAccount(userId ids.UserId) {
	delete(s.live, userId.UUID())
}

func (s *identityStore) ListOwnersWithoutIdentity(ctx context.Context, after ids.UserId, window int) (ports.OwnerScanPage, error) {
	s.scans = append(s.scans, after)
	if s.stallOnScan > 0 && len(s.scans) == s.stallOnScan {
		<-ctx.Done()
		return ports.OwnerScanPage{}, fmt.Errorf("list owners without identity: %w", ctx.Err())
	}
	if s.err != nil {
		return ports.OwnerScanPage{}, s.err
	}
	if window <= 0 {
		return ports.OwnerScanPage{}, fmt.Errorf("window must be positive, got %d", window)
	}
	var keys []uuid.UUID
	for _, owner := range s.queue.UserIds() {
		id := owner.UUID()
		if bytes.Compare(id[:], afterKey(after)) > 0 {
			keys = append(keys, id)
		}
	}
	slices.SortFunc(keys, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	page := ports.OwnerScanPage{Next: after, Done: len(keys) < window}
	for _, id := range keys[:min(window, len(keys))] {
		page.Next = ids.NewUserId(id)
		if !s.live[id] {
			page.Orphaned = append(page.Orphaned, page.Next)
		}
	}
	return page, nil
}

func afterKey(after ids.UserId) []byte {
	key := after.UUID()
	return key[:]
}

func saveQueueOf(t *testing.T, svc *service.QueueService, identities *identityStore, sourceId string) ids.UserId {
	t.Helper()
	user := testUser()
	if err := svc.Save(t.Context(), user, service.SaveQueueStateInput{
		TrackIds:       []domain.TrackID{trk("a"), trk("b")},
		CurrentIdx:     1,
		RepeatMode:     "off",
		LegacySourceId: domain.SourceID(sourceId),
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	identities.live[user.UUID()] = true
	return user
}

func newSweeper(t *testing.T, deps service.ErasureSweeperDeps) *service.ErasureSweeper {
	t.Helper()
	sweeper, err := service.NewErasureSweeper(deps)
	if err != nil {
		t.Fatalf("NewErasureSweeper: %v", err)
	}
	return sweeper
}

func newSweep(t *testing.T, repo *memory.QueueStateRepo, identities *identityStore) *service.ErasureSweeper {
	t.Helper()
	return newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})
}

func TestForgetDeletedIdentities_ErasesTheQueueStateOfADeletedAccount(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	svc := newQueueService(t, repo, &fakeNowPlaying{}, clock.Now)
	deleted := saveQueueOf(t, svc, identities, "search:mac demarco")
	stillRegistered := saveQueueOf(t, svc, identities, "search:pino daniele")
	identities.deleteAccount(deleted)

	forgotten, err := newSweep(t, repo, identities).Execute(t.Context())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if forgotten != 1 {
		t.Errorf("forgot %d accounts, want 1", forgotten)
	}
	if stored, _ := repo.GetForUser(t.Context(), deleted); stored != nil {
		t.Errorf("queue state of a deleted account survived the sweep: %+v", stored)
	}
	if stored, _ := repo.GetForUser(t.Context(), stillRegistered); stored == nil {
		t.Error("the sweep erased a user whose account still exists")
	}
}

func TestForgetDeletedIdentities_LeavesTheSelfServiceAuditRecord(t *testing.T) {
	logs := captureLogs(t)
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	const privateSourceId = "search:mac demarco"
	deleted := saveQueueOf(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, privateSourceId)
	identities.deleteAccount(deleted)

	if _, err := newSweep(t, repo, identities).Execute(t.Context()); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	rec := auditRecord(t, logs, "playback.queue_state_forgotten")
	if rec["action"] != "queue_state.forget" {
		t.Errorf("action = %v, want queue_state.forget", rec["action"])
	}
	if rec["user_id"] != deleted.String() {
		t.Errorf("user_id = %v, want the erased account %q", rec["user_id"], deleted.String())
	}
	if rec["object"] != "playback_queue_state" {
		t.Errorf("object = %v, want playback_queue_state", rec["object"])
	}
	if out := logs.String(); strings.Contains(out, privateSourceId) {
		t.Errorf("the audit trail leaks the PII it says was erased; logs=%s", out)
	}
}

func TestForgetDeletedIdentities_UnreadableIdentityStoreErasesNothing(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	user := saveQueueOf(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, "search:pino daniele")
	identities.err = fmt.Errorf("query: %w", domain.ErrIdentityStoreUnavailable)

	forgotten, err := newSweep(t, repo, identities).Execute(t.Context())
	if !errors.Is(err, domain.ErrIdentityStoreUnavailable) {
		t.Fatalf("Execute = %v, want ErrIdentityStoreUnavailable", err)
	}

	if forgotten != 0 {
		t.Errorf("forgot %d accounts against an unreadable identity store, want 0", forgotten)
	}
	if stored, _ := repo.GetForUser(t.Context(), user); stored == nil {
		t.Error("the sweep erased a live user's queue state on an unreadable identity store")
	}
}

func TestForgetDeletedIdentities_ListingFailureIsReported(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	dbDown := errors.New("connection refused")
	identities.err = dbDown

	forgotten, err := newSweep(t, repo, identities).Execute(t.Context())

	if !errors.Is(err, dbDown) {
		t.Fatalf("Execute = %v, want the listing failure propagated", err)
	}
	if forgotten != 0 {
		t.Errorf("forgot %d accounts on a failed listing, want 0", forgotten)
	}
}

func TestForgetDeletedIdentities_FailedErasureStopsTheRun(t *testing.T) {
	logs := captureLogs(t)
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	deleted := saveQueueOf(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, "search:mac demarco")
	identities.deleteAccount(deleted)
	dbDown := errors.New("connection refused")
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, &undeletableQueueRepo{Err: dbDown}, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	forgotten, err := svc.Execute(t.Context())

	if !errors.Is(err, dbDown) {
		t.Fatalf("Execute = %v, want the refused erasure propagated", err)
	}
	if forgotten != 0 {
		t.Errorf("counted %d erasures that did not happen, want 0", forgotten)
	}
	if out := logs.String(); strings.Contains(out, "playback.queue_state_forgotten") {
		t.Errorf("an erasure that never happened was audited as done; logs=%s", out)
	}
}

func TestForgetDeletedIdentities_ErasesABacklogAcrossBatchesInOneRun(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	svc := newQueueService(t, repo, &fakeNowPlaying{}, clock.Now)
	const overflow = 3
	for range ownerScanWindow + overflow {
		identities.deleteAccount(saveQueueOf(t, svc, identities, "search:pino daniele"))
	}

	forgotten, err := newSweep(t, repo, identities).Execute(t.Context())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if forgotten != ownerScanWindow+overflow {
		t.Errorf("run forgot %d accounts, want the whole backlog of %d", forgotten, ownerScanWindow+overflow)
	}
	if repo.Len() != 0 {
		t.Errorf("%d deleted accounts still hold queue state after one run", repo.Len())
	}
}

type failingOwnersQueueRepo struct {
	*memory.QueueStateRepo
	failing  map[ids.UserId]error
	attempts map[ids.UserId]int
}

func (r *failingOwnersQueueRepo) DeleteForUsers(ctx context.Context, userIds []ids.UserId) error {
	for _, userId := range userIds {
		if r.attempts != nil {
			r.attempts[userId]++
		}
	}
	for _, userId := range userIds {
		if err := r.failing[userId]; err != nil {
			return err
		}
	}
	return errtest.Surface(r.QueueStateRepo.DeleteForUsers(ctx, userIds))
}

type endlessListing struct {
	owner ids.UserId
	calls int
}

func (l *endlessListing) ListOwnersWithoutIdentity(_ context.Context, _ ids.UserId, _ int) (ports.OwnerScanPage, error) {
	l.calls++
	return ports.OwnerScanPage{Orphaned: []ids.UserId{l.owner}, Next: l.owner}, nil
}

func TestForgetDeletedIdentities_AFailingPageIsKeptForTheNextRunAndTheScanGoesOn(t *testing.T) {
	repo := newFailingOwnersRepo()
	identities := newIdentityStore(repo.QueueStateRepo)
	svc := newQueueService(t, repo, &fakeNowPlaying{}, clock.Now)
	owners := deletedOwnersInKeyOrder(t, svc, identities, ownerScanWindow+1)
	dbDown := errors.New("connection refused")
	repo.failing[owners[0]] = dbDown
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: svc, Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	forgotten, err := sweep.Execute(t.Context())

	if !errors.Is(err, dbDown) {
		t.Fatalf("Execute = %v, want the failed page reported", err)
	}
	if !strings.Contains(err.Error(), owners[0].String()) {
		t.Errorf("Execute = %v, want the error to name the first owner %s of the page it could not erase", err, owners[0])
	}
	if forgotten != 1 || repo.Len() != ownerScanWindow {
		t.Fatalf("run forgot %d and left %d, want the page after the failed one erased and the failed page of %d kept", forgotten, repo.Len(), ownerScanWindow)
	}

	delete(repo.failing, owners[0])
	forgotten, err = sweep.Execute(t.Context())
	if err != nil || forgotten != ownerScanWindow || repo.Len() != 0 {
		t.Fatalf("next run = (%d, %v) leaving %d, want the kept page of %d erased", forgotten, err, repo.Len(), ownerScanWindow)
	}
}

type countingEraseRepo struct {
	*memory.QueueStateRepo
	batches int
}

func (r *countingEraseRepo) DeleteForUsers(ctx context.Context, userIds []ids.UserId) error {
	r.batches++
	return errtest.Surface(r.QueueStateRepo.DeleteForUsers(ctx, userIds))
}

func TestForgetDeletedIdentities_ErasesEachPageWithOneStatement(t *testing.T) {
	repo := &countingEraseRepo{QueueStateRepo: memory.NewQueueStateRepo(clock.Now)}
	identities := newIdentityStore(repo.QueueStateRepo)
	svc := newQueueService(t, repo, &fakeNowPlaying{}, clock.Now)
	deletedOwnersInKeyOrder(t, svc, identities, ownerScanWindow+3)
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: svc, Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	forgotten, err := sweep.Execute(t.Context())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if forgotten != ownerScanWindow+3 || repo.batches != 2 {
		t.Errorf("run forgot %d accounts in %d erase statements, want %d in 2, one per page", forgotten, repo.batches, ownerScanWindow+3)
	}
}

func TestForgetDeletedIdentities_EndlessScanStopsAtTheRunBudget(t *testing.T) {
	listing := &endlessListing{owner: ids.NewUserId(ids.Real())}
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: listing, Queues: newQueueService(t, memory.NewQueueStateRepo(clock.Now), &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: 20 * time.Millisecond})

	started := clock.Now()
	_, err := sweep.Execute(t.Context())
	if err != nil {
		t.Fatalf("Execute = %v, want a spent budget to end the run quietly", err)
	}
	if elapsed := clock.Now().Sub(started); elapsed > 2*time.Second {
		t.Errorf("run took %s, want it bounded by its 20ms budget", elapsed)
	}
	if listing.calls < 2 {
		t.Errorf("listed %d pages, want the run to keep paging until its budget", listing.calls)
	}
}

func deletedOwnersInKeyOrder(t *testing.T, svc *service.QueueService, identities *identityStore, n int) []ids.UserId {
	t.Helper()
	var owners []ids.UserId
	for range n {
		owner := saveQueueOf(t, svc, identities, "search:pino daniele")
		identities.deleteAccount(owner)
		owners = append(owners, owner)
	}
	slices.SortFunc(owners, func(a, b ids.UserId) int {
		ka, kb := a.UUID(), b.UUID()
		return bytes.Compare(ka[:], kb[:])
	})
	return owners
}

func runScans(t *testing.T, sweep *service.ErasureSweeper, identities *identityStore) (int, []ids.UserId, error) {
	t.Helper()
	identities.scans = nil
	forgotten, err := sweep.Execute(t.Context())
	return forgotten, identities.scans, errtest.Surface(err)
}

func TestForgetDeletedIdentities_OneRunFinishesAMultiPageTable(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	owners := deletedOwnersInKeyOrder(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, 2*ownerScanWindow-1)
	sweep := newSweep(t, repo, identities)

	forgotten, scans, err := runScans(t, sweep, identities)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if forgotten != len(owners) || repo.Len() != 0 {
		t.Fatalf("one run forgot %d accounts and left %d, want all %d erased in a single pass", forgotten, repo.Len(), len(owners))
	}
	if want := []ids.UserId{{}, owners[ownerScanWindow-1]}; !slices.Equal(scans, want) {
		t.Errorf("run scanned after %v, want every page of the table %v", scans, want)
	}
	if _, scans, _ := runScans(t, sweep, identities); len(scans) == 0 || !scans[0].IsZero() {
		t.Errorf("the run after a finished pass scanned after %v, want it to start over", scans)
	}
}

func TestForgetDeletedIdentities_RunStopsAtItsDeadlineAndResumes(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	owners := deletedOwnersInKeyOrder(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, ownerScanWindow+1)
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: stallingRunBudget})
	identities.stallOnScan = 2

	forgotten, _, err := runScans(t, sweep, identities)
	if err != nil {
		t.Fatalf("Execute(first run) = %v, want a spent budget to end the run quietly", err)
	}
	if forgotten != ownerScanWindow {
		t.Fatalf("first run forgot %d accounts before its deadline, want the %d on the page it finished", forgotten, ownerScanWindow)
	}

	identities.stallOnScan = 0
	forgotten, scans, err := runScans(t, sweep, identities)
	if err != nil {
		t.Fatalf("Execute(second run): %v", err)
	}
	if !slices.Equal(scans, []ids.UserId{owners[ownerScanWindow-1]}) || forgotten != 1 {
		t.Fatalf("second run scanned after %v and forgot %d, want it to resume after the first page and erase the last owner", scans, forgotten)
	}
}

func liveOwnerWithKey(t *testing.T, svc *service.QueueService, identities *identityStore, key string) {
	t.Helper()
	owner := ids.NewUserId(uuid.MustParse(key))
	if err := svc.Save(t.Context(), owner, service.SaveQueueStateInput{TrackIds: []domain.TrackID{trk("a")}, RepeatMode: "off"}); err != nil {
		t.Fatalf("save: %v", err)
	}
	identities.live[owner.UUID()] = true
}

func TestForgetDeletedIdentities_RunStopsAtItsErasureCapAndResumes(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	svc := newQueueService(t, repo, &fakeNowPlaying{}, clock.Now)
	const live = 3
	for i := range live {
		liveOwnerWithKey(t, svc, identities, fmt.Sprintf("00000000-0000-0000-0000-%012d", i+1))
	}
	const overflow = 100
	owners := deletedOwnersInKeyOrder(t, svc, identities, maxErasuresPerRun+overflow)
	sweep := newSweep(t, repo, identities)

	forgotten, _, err := runScans(t, sweep, identities)
	if err != nil {
		t.Fatalf("Execute(first run) = %v, want the cap to end the run quietly", err)
	}
	if forgotten != maxErasuresPerRun || repo.Len() != live+overflow {
		t.Fatalf("first run forgot %d and left %d, want exactly the cap of %d erased, part way through a page", forgotten, repo.Len(), maxErasuresPerRun)
	}

	forgotten, scans, err := runScans(t, sweep, identities)
	if err != nil {
		t.Fatalf("Execute(second run): %v", err)
	}
	if len(scans) == 0 || scans[0] != owners[maxErasuresPerRun-1] || forgotten != overflow || repo.Len() != live {
		t.Fatalf("second run scanned after %v and forgot %d leaving %d, want it to resume after the last erased owner and erase the other %d",
			scans, forgotten, repo.Len(), overflow)
	}
}

type stallingEraseRepo struct {
	*memory.QueueStateRepo
}

func (stallingEraseRepo) DeleteForUsers(ctx context.Context, _ []ids.UserId) error {
	<-ctx.Done()
	return fmt.Errorf("delete queue state: %w", ctx.Err())
}

func TestForgetDeletedIdentities_AnEraseCutOffByTheRunBudgetIsNotAFailure(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	owners := deletedOwnersInKeyOrder(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, 1)
	stalled := newQueueService(t, stallingEraseRepo{repo}, &fakeNowPlaying{}, clock.Now)
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: stalled, Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: stallingRunBudget})

	forgotten, _, err := runScans(t, sweep, identities)
	if err != nil {
		t.Fatalf("Execute = %v, want an erase cut off by the spent budget to end the run quietly", err)
	}
	if forgotten != 0 || repo.Len() != len(owners) {
		t.Fatalf("run forgot %d and left %d queues, want nothing erased and the owner left for the next run", forgotten, repo.Len())
	}
}

func newFailingOwnersRepo() *failingOwnersQueueRepo {
	return &failingOwnersQueueRepo{QueueStateRepo: memory.NewQueueStateRepo(clock.Now), failing: map[ids.UserId]error{}, attempts: map[ids.UserId]int{}}
}

func TestForgetDeletedIdentities_PermanentlyFailingPageDoesNotBlockTheTable(t *testing.T) {
	repo := newFailingOwnersRepo()
	identities := newIdentityStore(repo.QueueStateRepo)
	owners := deletedOwnersInKeyOrder(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, 2*ownerScanWindow+1)
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: stallingRunBudget})
	dbDown := errors.New("connection refused")
	repo.failing[owners[0]] = dbDown
	identities.stallOnScan = 2

	forgotten, _, err := runScans(t, sweep, identities)
	if !errors.Is(err, dbDown) || forgotten != 0 || repo.attempts[owners[0]] != 1 {
		t.Fatalf("first run = (%d, %v) with %d attempts on the failing page, want nothing erased, the failure reported and 1 attempt",
			forgotten, err, repo.attempts[owners[0]])
	}

	identities.stallOnScan = 0
	forgotten, scans, err := runScans(t, sweep, identities)
	if !errors.Is(err, dbDown) {
		t.Fatalf("second run = %v, want the failing page reported again", err)
	}
	if repo.attempts[owners[0]] != 2 {
		t.Errorf("failing page attempted %d times after two runs, want it retried every run", repo.attempts[owners[0]])
	}
	if len(scans) == 0 || scans[0] != owners[ownerScanWindow-1] {
		t.Fatalf("second run scanned after %v, want the cursor past the failed first page", scans)
	}
	if forgotten != ownerScanWindow+1 || repo.Len() != ownerScanWindow {
		t.Fatalf("second run forgot %d and left %d, want the %d owners after the first page erased", forgotten, repo.Len(), ownerScanWindow+1)
	}

	delete(repo.failing, owners[0])
	if forgotten, _, err := runScans(t, sweep, identities); err != nil || forgotten != ownerScanWindow || repo.Len() != 0 {
		t.Errorf("third run = (%d, %v) leaving %d, want only the kept page retried and erased", forgotten, err, repo.Len())
	}
}

func TestForgetDeletedIdentities_RetriedOwnerLeavesTheRetrySetOnceErased(t *testing.T) {
	repo := newFailingOwnersRepo()
	identities := newIdentityStore(repo.QueueStateRepo)
	owners := deletedOwnersInKeyOrder(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, 3)
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})
	dbDown := errors.New("connection refused")
	repo.failing[owners[1]] = dbDown

	if forgotten, _, err := runScans(t, sweep, identities); !errors.Is(err, dbDown) || forgotten != 0 {
		t.Fatalf("first run = (%d, %v), want the page kept and the failure reported", forgotten, err)
	}

	delete(repo.failing, owners[1])
	forgotten, _, err := runScans(t, sweep, identities)
	if err != nil || forgotten != len(owners) || repo.Len() != 0 {
		t.Fatalf("second run = (%d, %v) leaving %d, want the kept page erased on retry", forgotten, err, repo.Len())
	}
	if forgotten, _, err := runScans(t, sweep, identities); err != nil || forgotten != 0 || repo.attempts[owners[1]] != 2 {
		t.Errorf("third run = (%d, %v) with %d attempts on the erased owner, want it out of the retry set: 0 erased, 2 attempts",
			forgotten, err, repo.attempts[owners[1]])
	}
}

func TestForgetDeletedIdentities_FullRetrySetDropsAndCountsTheOverflow(t *testing.T) {
	repo := newFailingOwnersRepo()
	identities := newIdentityStore(repo.QueueStateRepo)
	owners := deletedOwnersInKeyOrder(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, maxRetryOwners+1)
	spy := &sweepMetricsSpy{}
	sweep := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: spy, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})
	for _, owner := range owners {
		repo.failing[owner] = errors.New("connection refused")
	}

	if _, _, err := runScans(t, sweep, identities); err == nil {
		t.Fatal("Execute must report the failed erases")
	}
	if spy.retryDropped != 1 {
		t.Errorf("%d drops counted, want the 1 owner past the cap of %d", spy.retryDropped, maxRetryOwners)
	}

	clear(repo.failing)
	identities.err = fmt.Errorf("query: %w", domain.ErrIdentityStoreUnavailable)
	if forgotten, _, _ := runScans(t, sweep, identities); forgotten != maxRetryOwners {
		t.Errorf("the retry pass alone erased %d owners, want the retry set capped at %d", forgotten, maxRetryOwners)
	}
}

type sweepMetricsSpy struct {
	idle         int
	erased       int
	scanTimeouts int
	retryDropped int
}

func (m *sweepMetricsSpy) SweepIdle()             { m.idle++ }
func (m *sweepMetricsSpy) QueueStateErased(n int) { m.erased += n }
func (m *sweepMetricsSpy) OwnerScanTimedOut()     { m.scanTimeouts++ }
func (m *sweepMetricsSpy) RetryOwnerDropped()     { m.retryDropped++ }

func TestForgetDeletedIdentities_IdleSweepIsCounted(t *testing.T) {
	logs := captureLogs(t)
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	identities.err = fmt.Errorf("query: %w", domain.ErrIdentityStoreUnavailable)
	spy := &sweepMetricsSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: spy, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	if _, err := svc.Execute(t.Context()); !errors.Is(err, domain.ErrIdentityStoreUnavailable) {
		t.Fatalf("Execute = %v, want ErrIdentityStoreUnavailable", err)
	}

	if spy.idle != 1 || spy.erased != 0 {
		t.Errorf("idle=%d erased=%d, want 1 and 0", spy.idle, spy.erased)
	}
	assertNoWarningLogged(t, logs)
}

func TestForgetDeletedIdentities_IdleSweepReturnsTheCause(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	identities.err = fmt.Errorf("query auth_user_ids: %w", domain.ErrIdentityStoreUnavailable)
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	_, err := svc.Execute(t.Context())

	if err == nil || !strings.Contains(err.Error(), "query auth_user_ids") {
		t.Errorf("Execute = %v, want the identity store's own failure in the returned error", err)
	}
}

func assertNoWarningLogged(t *testing.T, logs *logging.Capture) {
	t.Helper()
	out := logs.String()
	if strings.Contains(out, `"level":"WARN"`) || strings.Contains(out, `"level":"ERROR"`) {
		t.Errorf("the sweep logged a failure it also returns; the job runner logs the returned error once.\nlogs=%s", out)
	}
}

func TestForgetDeletedIdentities_ErasedAccountsAreCounted(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	user := saveQueueOf(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, "search:x")
	identities.deleteAccount(user)
	spy := &sweepMetricsSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: spy, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	if _, err := svc.Execute(t.Context()); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if spy.erased != 1 || spy.idle != 0 {
		t.Errorf("idle=%d erased=%d, want 0 and 1", spy.idle, spy.erased)
	}
}

func TestForgetDeletedIdentities_UnreadableIdentityStoreFailsTheRun(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	identities.err = fmt.Errorf("query: %w", domain.ErrIdentityStoreUnavailable)
	spy := &sweepMetricsSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: spy, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	forgotten, err := svc.Execute(t.Context())

	if !errors.Is(err, domain.ErrIdentityStoreUnavailable) {
		t.Fatalf("Execute = %v, want ErrIdentityStoreUnavailable", err)
	}
	if forgotten != 0 || spy.idle != 1 {
		t.Errorf("forgotten=%d idle=%d, want 0 and 1", forgotten, spy.idle)
	}
}

type reaperSpy struct {
	calls int
	err   error
}

func (r *reaperSpy) ReapErasedStates(_ context.Context) (int64, error) {
	r.calls++
	return 0, r.err
}

func TestForgetDeletedIdentities_ReapsWhenNoOwnerIsOrphaned(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	reaper := &reaperSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: reaper, RunBudget: service.DefaultSweepRunBudget})

	if _, err := svc.Execute(t.Context()); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if reaper.calls != 1 {
		t.Errorf("reaper ran %d times, want 1 even with no orphaned owners", reaper.calls)
	}
}

func TestForgetDeletedIdentities_ReapsWhenIdentityStoreIsUnavailable(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	identities.err = fmt.Errorf("query: %w", domain.ErrIdentityStoreUnavailable)
	reaper := &reaperSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: reaper, RunBudget: service.DefaultSweepRunBudget})

	if _, err := svc.Execute(t.Context()); !errors.Is(err, domain.ErrIdentityStoreUnavailable) {
		t.Fatalf("Execute = %v, want ErrIdentityStoreUnavailable", err)
	}

	if reaper.calls != 1 {
		t.Errorf("reaper ran %d times, want 1 while the identity store is down", reaper.calls)
	}
}

func TestForgetDeletedIdentities_ReapFailureDoesNotStopTheErasure(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	deleted := saveQueueOf(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, "search:x")
	identities.deleteAccount(deleted)
	dbDown := errors.New("connection refused")
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: silentSweepMetrics{}, Reaper: &reaperSpy{err: dbDown}, RunBudget: service.DefaultSweepRunBudget})

	forgotten, err := svc.Execute(t.Context())

	if forgotten != 1 {
		t.Errorf("forgot %d accounts after a reap failure, want 1", forgotten)
	}
	if !errors.Is(err, dbDown) {
		t.Errorf("Execute = %v, want the reap failure reported", err)
	}
}

func TestForgetDeletedIdentities_OwnerScanDeadlineIsCounted(t *testing.T) {
	logs := captureLogs(t)
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	identities.err = fmt.Errorf("list owners without identity: %w", context.DeadlineExceeded)
	spy := &sweepMetricsSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: spy, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})

	_, err := svc.Execute(t.Context())

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Execute = %v, want the scan deadline reported", err)
	}
	if spy.scanTimeouts != 1 || spy.idle != 0 {
		t.Errorf("scanTimeouts=%d idle=%d, want 1 and 0", spy.scanTimeouts, spy.idle)
	}
	assertNoWarningLogged(t, logs)
}

func TestForgetDeletedIdentities_CancelledRunIsNotAScanTimeout(t *testing.T) {
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	identities.err = context.DeadlineExceeded
	spy := &sweepMetricsSpy{}
	svc := newSweeper(t, service.ErasureSweeperDeps{Identities: identities, Queues: newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), Metrics: spy, Reaper: silentCleaner{}, RunBudget: service.DefaultSweepRunBudget})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := svc.Execute(ctx); err == nil {
		t.Fatal("Execute on a cancelled run must report the failure")
	}
	if spy.scanTimeouts != 0 {
		t.Errorf("scanTimeouts=%d, want 0 when the run itself was cancelled", spy.scanTimeouts)
	}
}

func TestForgetDeletedIdentities_AuditRecordNamesTheSweepTrigger(t *testing.T) {
	logs := captureLogs(t)
	repo := memory.NewQueueStateRepo(clock.Now)
	identities := newIdentityStore(repo)
	const privateSourceId = "search:mac demarco"
	deleted := saveQueueOf(t, newQueueService(t, repo, &fakeNowPlaying{}, clock.Now), identities, privateSourceId)
	identities.deleteAccount(deleted)

	if _, err := newSweep(t, repo, identities).Execute(t.Context()); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	rec := auditRecord(t, logs, "playback.queue_state_forgotten")
	if rec["trigger"] != "sweep" {
		t.Errorf("trigger = %v, want sweep", rec["trigger"])
	}
	if rec["action"] != "queue_state.forget" || rec["user_id"] != deleted.String() || rec["object"] != "playback_queue_state" {
		t.Errorf("record = %v, want action, user_id and object unchanged", rec)
	}
	if out := logs.String(); strings.Contains(out, privateSourceId) {
		t.Errorf("the audit trail leaks the PII it says was erased; logs=%s", out)
	}
}

func TestNewErasureSweeper_RefusesAMissingCollaboratorOrBudget(t *testing.T) {
	complete := service.ErasureSweeperDeps{
		Identities: &identityStore{queue: memory.NewQueueStateRepo(clock.Now), live: map[uuid.UUID]bool{}},
		Queues:     newQueueService(t, memory.NewQueueStateRepo(clock.Now), &fakeNowPlaying{}, clock.Now),
		Metrics:    silentSweepMetrics{},
		Reaper:     silentCleaner{},
		RunBudget:  time.Second,
	}
	cases := map[string]struct {
		without func(*service.ErasureSweeperDeps)
		want    error
	}{
		"no identity lister": {func(d *service.ErasureSweeperDeps) { d.Identities = nil }, ports.ErrCollaboratorRequired},
		"no queue service":   {func(d *service.ErasureSweeperDeps) { d.Queues = nil }, ports.ErrCollaboratorRequired},
		"no metrics":         {func(d *service.ErasureSweeperDeps) { d.Metrics = nil }, ports.ErrCollaboratorRequired},
		"no reaper":          {func(d *service.ErasureSweeperDeps) { d.Reaper = nil }, ports.ErrCollaboratorRequired},
		"no run budget":      {func(d *service.ErasureSweeperDeps) { d.RunBudget = 0 }, service.ErrInvalidRunBudget},
	}
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			deps := complete
			tt.without(&deps)

			sweeper, err := service.NewErasureSweeper(deps)

			if !errors.Is(err, tt.want) || sweeper != nil {
				t.Fatalf("NewErasureSweeper = (%v, %v), want %v and no sweeper", sweeper, err, tt.want)
			}
		})
	}
	if _, err := service.NewErasureSweeper(complete); err != nil {
		t.Fatalf("NewErasureSweeper(complete deps) = %v, want a sweeper", err)
	}
}

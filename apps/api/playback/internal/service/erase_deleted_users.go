package service

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	ownerScanWindow   = 500
	maxRetryOwners    = 1000
	maxErasuresPerRun = 1000
)

type ErasureSweeper struct {
	identities ports.DeletedUserDataLister
	queue      *QueueService
	metrics    ports.ErasureSweepMetrics
	reaper     ports.DeletedUserDataCleaner
	scanWindow int
	runBudget  time.Duration
	retryCap   int
	runCap     int

	mu          sync.Mutex
	resumeAfter ids.UserId
	retryOwners []ids.UserId
}

type ErasureSweeperDeps struct {
	Identities ports.DeletedUserDataLister
	Queues     *QueueService
	Metrics    ports.ErasureSweepMetrics
	Reaper     ports.DeletedUserDataCleaner
	RunBudget  time.Duration
}

var ErrInvalidRunBudget = errors.New("the erasure run budget must be positive")

func NewErasureSweeper(d ErasureSweeperDeps) (*ErasureSweeper, error) {
	switch {
	case d.Identities == nil:
		return nil, fmt.Errorf("NewErasureSweeper: the identity lister: %w", ports.ErrCollaboratorRequired)
	case d.Queues == nil:
		return nil, fmt.Errorf("NewErasureSweeper: the queue service: %w", ports.ErrCollaboratorRequired)
	case d.Metrics == nil:
		return nil, fmt.Errorf("NewErasureSweeper: the sweep metrics: %w", ports.ErrCollaboratorRequired)
	case d.Reaper == nil:
		return nil, fmt.Errorf("NewErasureSweeper: the reaper: %w", ports.ErrCollaboratorRequired)
	case d.RunBudget <= 0:
		return nil, fmt.Errorf("NewErasureSweeper: %w", ErrInvalidRunBudget)
	}
	return &ErasureSweeper{
		identities: d.Identities,
		queue:      d.Queues,
		metrics:    d.Metrics,
		reaper:     d.Reaper,
		scanWindow: ownerScanWindow,
		runBudget:  d.RunBudget,
		retryCap:   maxRetryOwners,
		runCap:     maxErasuresPerRun,
	}, nil
}

type sweepRun struct {
	forgotten int
	erasable  int
	failures  []error
	cursor    ids.UserId
}

type eraseOutcome struct {
	forgotten   int
	failures    []error
	failed      []ids.UserId
	unattempted []ids.UserId
}

func (o eraseOutcome) interrupted() bool {
	return len(o.unattempted) > 0
}

func (s *ErasureSweeper) Execute(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	run := &sweepRun{cursor: s.resumeAfter, erasable: s.runCap}
	if err := s.reapErasedStates(ctx); err != nil {
		run.failures = append(run.failures, err)
	}
	runCtx, cancel := context.WithTimeout(ctx, s.runBudget)
	defer cancel()
	if s.retryFailedOwners(ctx, runCtx, run) {
		s.scanOwners(ctx, runCtx, run)
	}
	s.resumeAfter = run.cursor
	logDeletedIdentitySweep(ctx, run.forgotten)
	return run.forgotten, errors.Join(run.failures...)
}

func (s *ErasureSweeper) retryFailedOwners(ctx, runCtx context.Context, run *sweepRun) bool {
	owners, held := run.take(s.retryOwners)
	s.retryOwners = nil
	outcome := s.forgetAll(runCtx, owners)
	s.settle(ctx, run, outcome)
	s.keepForRetry(ctx, outcome.unattempted)
	s.keepForRetry(ctx, held)
	if outcome.interrupted() {
		s.recordRunInterrupted(ctx, runCtx, run)
		return false
	}
	return true
}

func (s *ErasureSweeper) scanOwners(ctx, runCtx context.Context, run *sweepRun) {
	for {
		if run.erasable == 0 {
			logRunCapReached(ctx, run)
			return
		}
		page, err := s.identities.ListOwnersWithoutIdentity(runCtx, run.cursor, s.scanWindow)
		if err != nil {
			s.recordScanFailure(ctx, run, scanFailure{err: err, budgetSpent: ctx.Err() == nil && runCtx.Err() != nil})
			return
		}
		owners, held := run.take(page.Orphaned)
		outcome := s.forgetAll(runCtx, owners)
		s.settle(ctx, run, outcome)
		if outcome.interrupted() {
			s.recordRunInterrupted(ctx, runCtx, run)
			return
		}
		if len(held) > 0 {
			run.cursor = owners[len(owners)-1]
			logRunCapReached(ctx, run)
			return
		}
		run.cursor = page.Next
		if page.Done {
			run.cursor = ids.UserId{}
			return
		}
	}
}

func (r *sweepRun) take(owners []ids.UserId) (taken, held []ids.UserId) {
	n := min(len(owners), r.erasable)
	return owners[:n], owners[n:]
}

func (s *ErasureSweeper) settle(ctx context.Context, run *sweepRun, outcome eraseOutcome) {
	run.forgotten += outcome.forgotten
	run.erasable -= outcome.forgotten
	run.failures = append(run.failures, outcome.failures...)
	s.keepForRetry(ctx, outcome.failed)
}

func (s *ErasureSweeper) keepForRetry(ctx context.Context, owners []ids.UserId) {
	kept := make(map[ids.UserId]struct{}, len(s.retryOwners)+len(owners))
	for _, owner := range s.retryOwners {
		kept[owner] = struct{}{}
	}
	for _, owner := range owners {
		if _, ok := kept[owner]; ok {
			continue
		}
		if len(s.retryOwners) >= s.retryCap {
			slog.WarnContext(logging.ContextWithSubjectUser(ctx, owner.String()), "playback.deleted_identity_retry_owner_dropped")
			s.metrics.RetryOwnerDropped()
			continue
		}
		s.retryOwners = append(s.retryOwners, owner)
		kept[owner] = struct{}{}
	}
}

type scanFailure struct {
	err         error
	budgetSpent bool
}

func (s *ErasureSweeper) recordScanFailure(ctx context.Context, run *sweepRun, failure scanFailure) {
	switch {
	case errors.Is(failure.err, domain.ErrIdentityStoreUnavailable):
		s.metrics.SweepIdle()
		run.failures = append(run.failures, fmt.Errorf("deleted identity sweep idle: %w", failure.err))
	case failure.budgetSpent:
		logRunBudgetSpent(ctx, run)
	default:
		s.recordOwnerScanTimeout(ctx, failure.err)
		run.failures = append(run.failures, fmt.Errorf("list deleted identities: %w", failure.err))
	}
}

func (s *ErasureSweeper) recordRunInterrupted(ctx, runCtx context.Context, run *sweepRun) {
	if err := ctx.Err(); err != nil {
		run.failures = append(run.failures, fmt.Errorf("forget deleted identities: %w", err))
		return
	}
	logRunBudgetSpent(ctx, run)
}

func logRunBudgetSpent(ctx context.Context, run *sweepRun) {
	slog.InfoContext(ctx, "playback.deleted_identity_sweep_budget_spent", "accounts", run.forgotten)
}

func logRunCapReached(ctx context.Context, run *sweepRun) {
	slog.InfoContext(ctx, "playback.deleted_identity_sweep_cap_reached", "accounts", run.forgotten, "cap", maxErasuresPerRun)
}

func (s *ErasureSweeper) recordOwnerScanTimeout(ctx context.Context, err error) {
	if !errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		return
	}
	s.metrics.OwnerScanTimedOut()
}

func (s *ErasureSweeper) reapErasedStates(ctx context.Context) error {
	reaped, err := s.reaper.ReapErasedStates(ctx)
	if err != nil {
		return fmt.Errorf("reap erased queue states: %w", err)
	}
	if reaped > 0 {
		slog.InfoContext(ctx, "playback.erased_queue_states_reaped", "rows", reaped)
	}
	return nil
}

func (s *ErasureSweeper) forgetAll(ctx context.Context, owners []ids.UserId) eraseOutcome {
	if len(owners) == 0 {
		return eraseOutcome{}
	}
	if ctx.Err() != nil {
		return eraseOutcome{unattempted: owners}
	}
	err := s.queue.ForgetDeletedAccounts(ctx, owners)
	switch {
	case err != nil && ctx.Err() != nil:
		return eraseOutcome{unattempted: owners}
	case err != nil:
		return eraseOutcome{
			failures: []error{fmt.Errorf("forget %d deleted identities from %s to %s: %w", len(owners), owners[0], owners[len(owners)-1], err)},
			failed:   owners,
		}
	}
	s.metrics.QueueStateErased(len(owners))
	return eraseOutcome{forgotten: len(owners)}
}

func logDeletedIdentitySweep(ctx context.Context, forgotten int) {
	if forgotten == 0 {
		return
	}
	slog.InfoContext(ctx, "playback.deleted_identity_queue_state_erased", "accounts", forgotten)
}

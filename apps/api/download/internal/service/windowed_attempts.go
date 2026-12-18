package service

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/logging"
	"altune/api/shared/parallel"
	"context"
	"fmt"
	"sync"
)

type attemptWindows struct {
	step *DownloadStep
}

func (s *attemptWindows) executeWindowed(ctx context.Context, ac *AcquisitionContext) (afterDownload, error) {
	failures := newDownloadFailures(ac.SearchUnavailable)
	holds := holdBook{ws: s.step.workspace}
	defer holds.discard(ctx)
	pending := ac.Ranked
	used, windowIndex := 0, nextWindowIndex(ac.Attempted)

	for len(pending) > 0 {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return afterDownload{}, fmt.Errorf("download cancelled: %w", ctxErr)
		}
		if holds.muxedRetrySpent() {
			recordNotAttempted(ac, pending)
			break
		}
		var window []domain.AudioCandidate
		window, pending = s.nextWindow(ctx, ac, pending, used, &failures)
		if len(window) == 0 {
			break
		}
		used += len(window)
		recordWindow(ac, window, windowIndex)
		windowIndex++
		results := s.runWindow(ctx, ac, window)
		if downloaded, won := mergeWindow(ctx, s.step.workspace, ac, results, &holds, &failures); won {
			return downloaded, nil
		}
	}
	return s.step.settle(ctx, ac, &holds, &failures)
}

func (s *attemptWindows) nextWindow(
	ctx context.Context,
	ac *AcquisitionContext,
	pending []domain.AudioCandidate,
	used int,
	failures *downloadFailures,
) (window, rest []domain.AudioCandidate) {
	limit := min(s.step.width, MaxDownloadAttempts-used)
	for i, candidate := range pending {
		if len(window) == limit {
			return window, remainingAfter(ac, pending[i:], used+len(window))
		}
		if failures.sourceDead(candidate) {
			recordSourceDead(ac, candidate)
			continue
		}
		if !ac.lengths().Plausible(candidate) {
			recordImplausibleDuration(ctx, ac, candidate)
			continue
		}
		window = append(window, candidate)
	}
	return window, nil
}

func nextWindowIndex(attempted []AttemptedCandidate) int {
	next := 0
	for _, a := range attempted {
		next = max(next, a.Window+1)
	}
	return next
}

func recordWindow(ac *AcquisitionContext, window []domain.AudioCandidate, index int) {
	for _, candidate := range window {
		ac.Attempted = append(ac.Attempted, AttemptedCandidate{URL: candidate.URL, Window: index})
	}
}

func remainingAfter(ac *AcquisitionContext, rest []domain.AudioCandidate, started int) []domain.AudioCandidate {
	if started < MaxDownloadAttempts {
		return rest
	}
	recordNotAttempted(ac, rest)
	return nil
}

func (s *attemptWindows) runWindow(ctx context.Context, ac *AcquisitionContext, window []domain.AudioCandidate) []attempt {
	results := make([]attempt, len(window))
	cutoff := newSlotCutoff(len(window))
	g := parallel.New("acquisition.download_attempt_panic", len(window))
	for rank := range window {
		g.Go(ctx, func() {
			slotCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			cutoff.enter(rank, cancel)
			results[rank] = s.guardedWindowAttempt(slotCtx, ac, window[rank])
			if results[rank].status == attemptAccepted && !results[rank].muxed() {
				cutoff.cancelAfter(rank)
			}
		})
	}
	_ = g.Wait()
	return results
}

type slotCutoff struct {
	mu      sync.Mutex
	cancels []context.CancelFunc
	from    int
}

func newSlotCutoff(slots int) *slotCutoff {
	return &slotCutoff{cancels: make([]context.CancelFunc, slots), from: slots}
}

func (c *slotCutoff) enter(rank int, cancel context.CancelFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cancels[rank] = cancel
	if rank >= c.from {
		cancel()
	}
}

func (c *slotCutoff) cancelAfter(rank int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.from = min(c.from, rank+1)
	for _, cancel := range c.cancels[c.from:] {
		if cancel != nil {
			cancel()
		}
	}
}

func (s *attemptWindows) guardedWindowAttempt(ctx context.Context, ac *AcquisitionContext, candidate domain.AudioCandidate) attempt {
	var result attempt
	panicked := background.SafeRun(ctx, "acquisition.download_attempt_panic", func() { result = s.runWindowAttempt(ctx, ac, candidate) }, logging.KeyTrackID, ac.Track.ID.String())
	if panicked != nil {
		return attempt{candidate: candidate, rejection: &downloadRejection{
			stage: RejectDownload, reason: "download failed", err: panicked,
		}}
	}
	return result
}

func (s *attemptWindows) runWindowAttempt(ctx context.Context, ac *AcquisitionContext, candidate domain.AudioCandidate) attempt {
	tmpDir, err := s.step.workspace.Create("*")
	if err != nil {
		return attempt{candidate: candidate, rejection: &downloadRejection{
			stage: RejectDownload, reason: "download failed", err: fmt.Errorf("create temp dir: %w", err),
		}}
	}
	return s.step.runAttempt(ctx, ac, candidate, tmpDir)
}

func mergeWindow(ctx context.Context, ws ports.ScratchFolder, ac *AcquisitionContext, results []attempt, holds *holdBook, failures *downloadFailures) (afterDownload, bool) {
	var downloaded afterDownload
	won := false
	for _, result := range results {
		if won && result.status != attemptRejected {
			removeScratch(ctx, ws, result.tmpDir)
			continue
		}
		if result.status == attemptAccepted {
			downloaded, won = holds.resolveAccepted(ctx, ac, result)
			continue
		}
		result.applyTo(ctx, ac)
		failures.noteAttempt(result)
		holds.offer(ctx, result)
	}
	return downloaded, won
}

package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/shared/background"
	"altune/api/shared/logging"
	"altune/api/shared/parallel"
	"context"
	"fmt"
	"sync"
)

type attemptWindows struct {
	step  *DownloadStep
	ac    *AcquisitionContext
	holds *heldAttempts
	errs  downloadErrors
}

func newAttemptWindows(step *DownloadStep, ac *AcquisitionContext) *attemptWindows {
	return &attemptWindows{step: step, ac: ac, holds: &heldAttempts{ws: step.workspace}, errs: newDownloadErrors(ac.SearchUnavailable)}
}

func (s *attemptWindows) run(ctx context.Context) (afterDownload, error) {
	ac := s.ac
	defer s.holds.discard(ctx)
	pending := ac.Ranked
	used, windowIndex := 0, nextWindowIndex(ac.Attempted)

	for len(pending) > 0 {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return afterDownload{}, fmt.Errorf("download cancelled: %w", ctxErr)
		}
		if s.holds.muxedRetrySpent() {
			recordNotAttempted(ac, pending)
			break
		}
		var window []core.AudioCandidate
		window, pending = s.nextWindow(ctx, pending, used)
		if len(window) == 0 {
			break
		}
		used += len(window)
		recordWindow(ac, window, windowIndex)
		windowIndex++
		results := s.runWindow(ctx, window)
		if downloaded, won := s.mergeWindow(ctx, results); won {
			return downloaded, nil
		}
	}
	return s.step.acceptHeld(ctx, ac, s.holds, &s.errs)
}

func (s *attemptWindows) nextWindow(
	ctx context.Context,
	pending []core.AudioCandidate,
	used int,
) (window, rest []core.AudioCandidate) {
	ac := s.ac
	limit := min(s.step.width, attempts.MaxDownloads-used)
	for i, candidate := range pending {
		if len(window) == limit {
			return window, remainingAfter(ac, pending[i:], used+len(window))
		}
		if s.errs.sourceDead(candidate) {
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

func recordWindow(ac *AcquisitionContext, window []core.AudioCandidate, index int) {
	for _, candidate := range window {
		ac.Attempted = append(ac.Attempted, AttemptedCandidate{URL: candidate.URL, Window: index})
	}
}

func remainingAfter(ac *AcquisitionContext, rest []core.AudioCandidate, started int) []core.AudioCandidate {
	if started < attempts.MaxDownloads {
		return rest
	}
	recordNotAttempted(ac, rest)
	return nil
}

func (s *attemptWindows) runWindow(ctx context.Context, window []core.AudioCandidate) []attempt {
	results := make([]attempt, len(window))
	cutoff := newSlotCutoff(len(window))
	g := parallel.New("acquisition.download_attempt_panic", len(window))
	for rank := range window {
		g.Go(ctx, func() {
			slotCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			cutoff.enter(rank, cancel)
			results[rank] = s.guardedWindowAttempt(slotCtx, window[rank])
			if results[rank].status == attempts.Accepted && !results[rank].muxed() {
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

func (s *attemptWindows) guardedWindowAttempt(ctx context.Context, candidate core.AudioCandidate) attempt {
	var result attempt
	panicked := background.SafeRun(ctx, "acquisition.download_attempt_panic", func() { result = s.runWindowAttempt(ctx, candidate) }, logging.KeyTrackID, s.ac.Track.ID.String())
	if panicked != nil {
		return attempt{candidate: candidate, rejection: &downloadRejection{
			stage: RejectDownload, reason: "download failed", err: panicked,
		}}
	}
	return result
}

func (s *attemptWindows) runWindowAttempt(ctx context.Context, candidate core.AudioCandidate) attempt {
	tmpDir, err := s.step.workspace.Create("*")
	if err != nil {
		return attempt{candidate: candidate, rejection: &downloadRejection{
			stage: RejectDownload, reason: "download failed", err: fmt.Errorf("create temp dir: %w", err),
		}}
	}
	return s.step.runAttempt(ctx, trial{ac: s.ac, candidate: candidate}, tmpDir)
}

func (s *attemptWindows) mergeWindow(ctx context.Context, results []attempt) (afterDownload, bool) {
	var downloaded afterDownload
	won := false
	for _, result := range results {
		if won && result.status != attempts.Refused {
			removeScratch(ctx, s.step.workspace, result.tmpDir)
			continue
		}
		if result.status == attempts.Accepted {
			downloaded, won = s.holds.resolveAccepted(ctx, s.ac, result)
			continue
		}
		result.applyTo(ctx, s.ac)
		s.errs.noteAttempt(result)
		s.holds.offer(ctx, result)
	}
	return downloaded, won
}

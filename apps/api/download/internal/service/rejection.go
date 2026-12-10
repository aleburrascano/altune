package service

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"log/slog"
	"time"
)

const priorRejectionWindow = 30 * 24 * time.Hour

type rejectionMemoryDeps struct {
	Store ports.RejectionStore
	Now   clock.Func
}

type rejectionMemory struct {
	store ports.RejectionStore
	now   clock.Func
}

func newRejectionMemory(deps rejectionMemoryDeps) rejectionMemory {
	return rejectionMemory{store: deps.Store, now: deps.Now}
}

func (m rejectionMemory) record(ctx context.Context, ac *AcquisitionContext) {
	recs := LastingRejections(ac.Rejections, domain.TrackID(ac.Track.ID), ac.rejectionBasis())
	if len(recs) == 0 {
		return
	}
	settleCtx, cancel := settleContext(ctx)
	defer cancel()
	if err := m.store.Record(settleCtx, recs); err != nil {
		slog.WarnContext(ctx, "acquisition.rejection_record_failed",
			logging.KeyTrackID, ac.Track.ID, logging.KeyError, redact.LogError(err))
	}
}

func (m rejectionMemory) loadPrior(ctx context.Context, trackId ids.TrackId, ac *AcquisitionContext) {
	prior, err := m.store.Active(ctx, trackId, m.now().Add(-priorRejectionWindow))
	if err != nil {
		slog.WarnContext(ctx, "acquisition.rejection_load_failed",
			logging.KeyTrackID, ac.Track.ID, logging.KeyError, redact.LogError(err))
		return
	}
	ac.PriorRejections = prior
}

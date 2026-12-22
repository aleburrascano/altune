package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"errors"
	"log/slog"
)

func ResolveIdentity(ctx context.Context, recordings ports.RecordingResolver, ac *AcquisitionContext) {
	identity, err := recordings.Resolve(ctx, ac.Track.RecordingIdentity())
	if err != nil {
		slog.WarnContext(ctx, "acquisition.identity_resolve_failed",
			logging.KeyTrackID, ac.Track.ID.String(), logging.KeyError, redact.LogError(err))
	}
	identity = identity.PinnedTo(ac.Track.CatalogMBID)
	if identity.IsZero() {
		return
	}
	ac.Identity = identity
}

var ErrInPlaceUnavailable = errors.New("the stored file cannot be checked in place: no stored-audio reader or identifier is wired")

func storedEvidenceOf(ctx context.Context, codec ports.EvidenceCodec, track *core.TrackSnapshot) core.AcquisitionEvidence {
	if len(track.Evidence) == 0 {
		return core.AcquisitionEvidence{}
	}
	stored, err := codec.Decode(track.Evidence)
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.stored_evidence_unreadable",
			logging.KeyTrackID, track.ID.String(), logging.KeyError, redact.LogError(err))
		return core.AcquisitionEvidence{}
	}
	return stored
}

func storedSourceOf(ctx context.Context, codec ports.EvidenceCodec, track *core.TrackSnapshot) matching.JudgedSource {
	return matching.StoredSourceOf(track, storedEvidenceOf(ctx, codec, track))
}

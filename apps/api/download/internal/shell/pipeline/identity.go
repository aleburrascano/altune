package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"cmp"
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
	identity = withCatalogPin(identity, ac.Track.CatalogMBID)
	if identity.IsZero() {
		return
	}
	ac.Identity = identity
}

func withCatalogPin(identity core.ResolvedRecording, pin core.MBID) core.ResolvedRecording {
	if pin == "" || identity.MBID != "" {
		return identity
	}
	identity.MBID = pin
	return identity
}

var ErrInPlaceUnavailable = errors.New("the stored file cannot be checked in place: no stored-audio reader or identifier is wired")

const (
	basisFingerprint = "acoustid"
	basisPreview     = "preview"

	verdictPreview = "preview"
)

type comparison struct {
	basis        string
	score        float64
	bitErrorRate float64
}

func findingOf(verdict matching.Verdict, against comparison) Finding {
	if verdict.Kind == matching.RulingUnknown {
		return Finding{}
	}
	kind := matching.StoredVerdictOf(verdict.Kind)
	finding := Finding{
		Verdict:      string(kind),
		Fingerprint:  matching.FingerprintOf(kind),
		Basis:        against.basis,
		Score:        against.score,
		Lowers:       verdict.LowersStoredGrade,
		BitErrorRate: against.bitErrorRate,
	}
	if against.basis == basisPreview {
		finding.Verdict = verdictPreview
	}
	return finding
}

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

func storedSourceOf(ctx context.Context, codec ports.EvidenceCodec, track *core.TrackSnapshot) judgedSource {
	stored := storedEvidenceOf(ctx, codec, track)
	kind := cmp.Or(stored.SourceKind, core.FanUpload)
	if track.AudioSourceURL == nil || *track.AudioSourceURL == "" {
		kind = core.UserUpload
	}
	return judgedSource{kind: kind, title: stored.SourceTitle}
}

func previewTargetOf(track *core.TrackSnapshot) core.PreviewTarget {
	target := core.PreviewTarget{ISRC: deref(track.ISRC)}
	for _, source := range track.CatalogSources {
		if source.Provider == string(core.ProviderDeezer) {
			target.DeezerTrackID = core.DeezerTrackID(source.ExternalID)
		}
	}
	return target
}

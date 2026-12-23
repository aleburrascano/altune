package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/recording"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

const resolveLimit = 10

var (
	_ ports.RecordingResolver = (*IdentityResolver)(nil)
	_ ports.RecordingLookup   = (*IdentityResolver)(nil)
)

var ErrMissingResolverPort = errors.New("recording resolver: a required port is missing")

type ResolverPorts struct {
	Search      ports.RecordingSearch
	ISRC        ports.ISRCLookup
	Recording   ports.RecordingLookup
	Rerecording ports.RerecordingLookup
}

type IdentityResolver struct {
	search ports.RecordingSearch
	isrc   ports.ISRCLookup
	lookup ports.RecordingLookup
	rerecordingFinder
}

func NewIdentityResolver(p ResolverPorts) (*IdentityResolver, error) {
	missing := []struct {
		name string
		gone bool
	}{
		{"Search", p.Search == nil},
		{"ISRC", p.ISRC == nil},
		{"Recording", p.Recording == nil},
		{"Rerecording", p.Rerecording == nil},
	}
	for _, port := range missing {
		if port.gone {
			return nil, fmt.Errorf("%w: Ports.%s", ErrMissingResolverPort, port.name)
		}
	}
	return &IdentityResolver{search: p.Search, isrc: p.ISRC, lookup: p.Recording, rerecordingFinder: rerecordingFinder{rerecording: p.Rerecording}}, nil
}

func MustNewIdentityResolver(p ResolverPorts) *IdentityResolver {
	r, err := NewIdentityResolver(p)
	if err != nil {
		panic(err)
	}
	return r
}

func (r *IdentityResolver) RecordingByMBID(ctx context.Context, mbid core.MBID) (core.RecordingFacts, bool, error) {
	return r.lookup.RecordingByMBID(ctx, mbid)
}

func (r *IdentityResolver) Resolve(ctx context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	if q.RecordingMBID != "" {
		return r.resolvePinned(ctx, q), nil
	}
	identity, err := r.resolveFromSearch(ctx, q)
	anchored := r.anchorToISRC(ctx, q, identity)
	if err != nil && anchored.MBID == "" {
		return core.ResolvedRecording{}, err
	}
	return anchored, nil
}

func (r *IdentityResolver) resolvePinned(ctx context.Context, q music.RecordingIdentity) core.ResolvedRecording {
	pin := core.MBID(q.RecordingMBID)
	identity := r.pinnedIdentity(ctx, pin)
	searched, err := r.resolveFromSearch(ctx, q)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.pin_search_failed", "pinned_mbid", pin, logging.KeyError, err)
	}
	if searched.MBID != "" && searched.MBID != pin {
		slog.InfoContext(ctx, "acquisition.identity_pin_disagrees",
			"pinned_mbid", pin, "search_mbid", searched.MBID)
		return identity
	}
	if searched.MBID == pin {
		identity.Sources = searched.Sources
	}
	return identity
}

func (r *IdentityResolver) pinnedIdentity(ctx context.Context, pin core.MBID) core.ResolvedRecording {
	facts, found := r.pinnedFacts(ctx, pin)
	if !found {
		return core.ResolvedRecording{MBID: pin, MBIDs: []core.MBID{pin}}
	}
	identity := recording.Pinned(pin, facts)
	if identity.ISRC != "" {
		identity.MBIDs = recording.ReferenceSet(pin, r.isrcRecordings(ctx, identity.ISRC))
	}
	return identity
}

func (r *IdentityResolver) pinnedFacts(ctx context.Context, pin core.MBID) (core.RecordingFacts, bool) {
	facts, found, err := r.RecordingByMBID(ctx, pin)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.pinned_recording_lookup_failed", "pinned_mbid", pin, logging.KeyError, err)
		return core.RecordingFacts{}, false
	}
	if !found {
		slog.InfoContext(ctx, "acquisition.pinned_recording_unknown", "pinned_mbid", pin)
	}
	return facts, found
}

func (r *IdentityResolver) anchorToISRC(ctx context.Context, q music.RecordingIdentity, searched core.ResolvedRecording) core.ResolvedRecording {
	isrc := core.ISRC(q.ISRC)
	registered := r.isrcRecordings(ctx, isrc)
	anchored := recording.Anchor(recording.ISRCFacts{Searched: searched, CatalogLength: music.KnownTrackLength(q.DurationSeconds), ISRC: isrc, Registered: registered})
	switch anchored.Outcome {
	case recording.AnchorConfirmed:
		if anchored.CatalogLengthConflict {
			slog.InfoContext(ctx, "acquisition.catalog_length_conflict",
				"isrc", q.ISRC, "mbid", searched.MBID,
				"catalog_seconds", q.DurationSeconds, "reference_seconds", searched.Duration.Seconds())
		}
	case recording.AnchorAmbiguous:
		slog.InfoContext(ctx, "acquisition.isrc_anchor_ambiguous",
			"isrc", q.ISRC, "search_mbid", searched.MBID, "isrc_recordings", len(registered))
	case recording.AnchorAdopted:
		logAnchoredToISRC(ctx, isrc, searched.MBID, anchored.Identity.MBID)
	case recording.AnchorNoRecordings:
	case recording.AnchorUnknown:
		panic(fmt.Sprintf("anchoring ISRC %s gave no outcome", q.ISRC))
	default:
		panic(fmt.Sprintf("unknown anchor outcome %d", anchored.Outcome))
	}
	return anchored.Identity
}

func logAnchoredToISRC(ctx context.Context, isrc core.ISRC, searchMBID, isrcMBID core.MBID) {
	slog.InfoContext(ctx, "acquisition.identity_anchored_to_isrc",
		"isrc", isrc, "search_mbid", searchMBID, "isrc_mbid", isrcMBID)
	if searchMBID != "" {
		slog.InfoContext(ctx, "acquisition.reference_doubted",
			"search_mbid", searchMBID, "anchored_mbid", isrcMBID, "isrc", isrc)
	}
}

func (r *IdentityResolver) isrcRecordings(ctx context.Context, isrc core.ISRC) []core.ISRCRecording {
	if isrc == "" {
		return nil
	}
	recordings, err := r.isrc.RecordingsByISRC(ctx, isrc)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.isrc_lookup_failed", "isrc", isrc, logging.KeyError, err)
		return nil
	}
	return recordings
}

func (r *IdentityResolver) resolveFromSearch(ctx context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	if q.Title == "" || q.Artist == "" {
		return core.ResolvedRecording{}, nil
	}
	results, err := r.searchTracks(ctx, q)
	if err != nil || len(results) == 0 {
		return core.ResolvedRecording{}, err
	}
	return recording.FromSearch(results, q), nil
}

func (r *IdentityResolver) searchTracks(ctx context.Context, q music.RecordingIdentity) ([]music.RecordingIdentity, error) {
	results, err := r.search.SearchRecordings(ctx, q.Artist+" "+q.Title, resolveLimit)
	if err != nil {
		return nil, fmt.Errorf("resolve recording: %w", err)
	}
	return results, nil
}

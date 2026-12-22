package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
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
	identity := pinned(pin, facts)
	if identity.ISRC != "" {
		identity.MBIDs = referenceSet(pin, r.isrcRecordings(ctx, identity.ISRC))
	}
	return identity
}

func pinned(pin core.MBID, facts core.RecordingFacts) core.ResolvedRecording {
	identity := core.ResolvedRecording{MBID: pin, MBIDs: []core.MBID{pin}, Duration: facts.Duration}
	if len(facts.ISRCs) == 1 {
		identity.ISRC = facts.ISRCs[0]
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
	anchored := anchor(isrcFacts{Searched: searched, CatalogLength: music.KnownTrackLength(q.DurationSeconds), ISRC: isrc, Registered: registered})
	switch anchored.Outcome {
	case anchorConfirmed:
		if anchored.CatalogLengthConflict {
			slog.InfoContext(ctx, "acquisition.catalog_length_conflict",
				"isrc", q.ISRC, "mbid", searched.MBID,
				"catalog_seconds", q.DurationSeconds, "reference_seconds", searched.Duration.Seconds())
		}
	case anchorAmbiguous:
		slog.InfoContext(ctx, "acquisition.isrc_anchor_ambiguous",
			"isrc", q.ISRC, "search_mbid", searched.MBID, "isrc_recordings", len(registered))
	case anchorAdopted:
		logAnchoredToISRC(ctx, isrc, searched.MBID, anchored.Identity.MBID)
	case anchorNoRecordings:
	}
	return anchored.Identity
}

type isrcFacts struct {
	Searched      core.ResolvedRecording
	CatalogLength music.TrackLength
	ISRC          core.ISRC
	Registered    []core.ISRCRecording
}

type anchorOutcome int

const (
	anchorNoRecordings anchorOutcome = iota
	anchorConfirmed
	anchorAmbiguous
	anchorAdopted
)

type anchoring struct {
	Identity              core.ResolvedRecording
	Outcome               anchorOutcome
	CatalogLengthConflict bool
}

func anchor(f isrcFacts) anchoring {
	identity := f.Searched
	lengthDisagrees := durationDisagrees(f.CatalogLength, identity.Duration)
	identity.ReferenceDoubted = lengthDisagrees
	if len(f.Registered) == 0 {
		return anchoring{Identity: withReferenceSet(identity, identity.MBID, nil), Outcome: anchorNoRecordings}
	}
	if !isrcRegistersMBID(f.Registered, identity.MBID) {
		return anchorToMismatchedISRC(f, identity)
	}
	identity.ReferenceDoubted = false
	return anchoring{Identity: withReferenceSet(identity, identity.MBID, f.Registered), Outcome: anchorConfirmed, CatalogLengthConflict: lengthDisagrees}
}

func anchorToMismatchedISRC(f isrcFacts, identity core.ResolvedRecording) anchoring {
	identity.ReferenceDoubted = identity.ReferenceDoubted || identity.MBID != ""
	chosen, ok := closestRecording(f.Registered, expectedLength(f.CatalogLength, identity.Duration))
	if !ok {
		return anchoring{Identity: withReferenceSet(identity, identity.MBID, f.Registered), Outcome: anchorAmbiguous}
	}
	anchored := adoptRecording(identity, f.ISRC, chosen)
	return anchoring{Identity: withReferenceSet(anchored, anchored.MBID, f.Registered), Outcome: anchorAdopted}
}

func isrcRegistersMBID(recordings []core.ISRCRecording, mbid core.MBID) bool {
	for _, rec := range recordings {
		if rec.MBID == mbid {
			return true
		}
	}
	return false
}

func logAnchoredToISRC(ctx context.Context, isrc core.ISRC, searchMBID, isrcMBID core.MBID) {
	slog.InfoContext(ctx, "acquisition.identity_anchored_to_isrc",
		"isrc", isrc, "search_mbid", searchMBID, "isrc_mbid", isrcMBID)
	if searchMBID != "" {
		slog.InfoContext(ctx, "acquisition.reference_doubted",
			"search_mbid", searchMBID, "anchored_mbid", isrcMBID, "isrc", isrc)
	}
}

func withReferenceSet(identity core.ResolvedRecording, mbid core.MBID, recordings []core.ISRCRecording) core.ResolvedRecording {
	identity.MBIDs = referenceSet(mbid, recordings)
	return identity
}

func expectedLength(queried, searched music.TrackLength) music.TrackLength {
	if queried.Known() {
		return queried
	}
	return searched
}

func durationDisagrees(want, got music.TrackLength) bool {
	return want.Known() && got.Known() && !want.SameRecording(got)
}

func referenceSet(mbid core.MBID, recordings []core.ISRCRecording) []core.MBID {
	seen := make(map[core.MBID]bool, len(recordings)+1)
	var set []core.MBID
	add := func(id core.MBID) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		set = append(set, id)
	}
	add(mbid)
	for _, rec := range recordings {
		add(rec.MBID)
	}
	return set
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

func adoptRecording(identity core.ResolvedRecording, isrc core.ISRC, chosen core.ISRCRecording) core.ResolvedRecording {
	identity.MBID = chosen.MBID
	if identity.ISRC == "" {
		identity.ISRC = isrc
	}
	if chosen.Duration.Known() {
		identity.Duration = chosen.Duration
	}
	return identity
}

func closestRecording(recordings []core.ISRCRecording, want music.TrackLength) (core.ISRCRecording, bool) {
	if len(recordings) == 1 {
		return recordings[0], true
	}
	if !want.Known() {
		return core.ISRCRecording{}, false
	}
	var best core.ISRCRecording
	bestGap := math.Inf(1)
	for _, rec := range recordings {
		if !rec.Duration.Known() {
			continue
		}
		if gap := math.Abs(rec.Duration.Seconds() - want.Seconds()); gap < bestGap {
			best, bestGap = rec, gap
		}
	}
	return best, best.MBID != ""
}

func (r *IdentityResolver) resolveFromSearch(ctx context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	if q.Title == "" || q.Artist == "" {
		return core.ResolvedRecording{}, nil
	}
	results, err := r.searchTracks(ctx, q)
	if err != nil || len(results) == 0 {
		return core.ResolvedRecording{}, err
	}
	return fromSearch(results, q), nil
}

func fromSearch(results []music.RecordingIdentity, q music.RecordingIdentity) core.ResolvedRecording {
	best, ok := pickRecording(results, q)
	if !ok {
		return core.ResolvedRecording{}
	}
	return toIdentity(best)
}

func (r *IdentityResolver) searchTracks(ctx context.Context, q music.RecordingIdentity) ([]music.RecordingIdentity, error) {
	results, err := r.search.SearchRecordings(ctx, q.Artist+" "+q.Title, resolveLimit)
	if err != nil {
		return nil, fmt.Errorf("resolve recording: %w", err)
	}
	return results, nil
}

func pickByISRC(results []music.RecordingIdentity, isrc core.ISRC) (music.RecordingIdentity, bool) {
	if isrc == "" {
		return music.RecordingIdentity{}, false
	}
	for _, res := range results {
		if strings.EqualFold(res.ISRC, string(isrc)) {
			return res, true
		}
	}
	return music.RecordingIdentity{}, false
}

func pickRecording(results []music.RecordingIdentity, q music.RecordingIdentity) (music.RecordingIdentity, bool) {
	if res, ok := pickByISRC(results, core.ISRC(q.ISRC)); ok {
		return res, true
	}
	wantTitle := music.NormalizeForMatch(q.Title)
	wantArtist := music.NormalizeForMatch(q.Artist)
	wantLabels := music.RecordingLabels(q.Title)
	var best music.RecordingIdentity
	bestAgreement := -1
	for _, res := range results {
		if music.NormalizeForMatch(res.Title) != wantTitle || !slices.Equal(music.RecordingLabels(res.Title), wantLabels) {
			continue
		}
		if wantArtist != "" && music.NormalizeForMatch(res.Artist) != wantArtist {
			continue
		}
		if agreed := agreement(res, q); agreed > bestAgreement {
			best, bestAgreement = res, agreed
		}
	}
	return best, bestAgreement >= 0
}

func agreement(res, q music.RecordingIdentity) int {
	score := 0
	if album := music.NormalizeForMatch(q.Album); album != "" && music.NormalizeForMatch(res.Album) == album {
		score += 4
	}
	if q.Explicit != nil && res.Explicit != nil && *q.Explicit == *res.Explicit {
		score += 2
	}
	if q.Year != 0 && res.Year == q.Year {
		score++
	}
	if q.Position.Track != 0 && res.Position.Track == q.Position.Track {
		score++
	}
	return score
}

func toIdentity(res music.RecordingIdentity) core.ResolvedRecording {
	identity := core.ResolvedRecording{
		ISRC:     core.ISRC(res.ISRC),
		MBID:     core.MBID(res.RecordingMBID),
		Duration: music.KnownTrackLength(res.DurationSeconds),
	}
	for _, src := range res.Sources {
		if src.ExternalID != "" {
			identity.Sources = append(identity.Sources, core.ProviderRef{
				Provider: core.RecordingProvider(src.Provider), ExternalID: core.ExternalID(src.ExternalID), URL: src.URL,
			})
		}
	}
	return identity
}

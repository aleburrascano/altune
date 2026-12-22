package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/music"
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
)

const maxRerecordingLookups = 5

var _ ports.RerecordingFinder = (*IdentityResolver)(nil)

type rerecordingFinder struct {
	rerecording ports.RerecordingLookup
}

func (r *rerecordingFinder) FindRerecording(ctx context.Context, q core.RerecordingQuery) (core.TrackLabel, bool, error) {
	original, found, err := r.rerecording.RecordingDetail(ctx, q.OriginalMBID)
	if err != nil {
		return core.TrackLabel{}, false, fmt.Errorf("rerecording original %s: %w", q.OriginalMBID, err)
	}
	if !found {
		slog.InfoContext(ctx, "acquisition.rerecording_none", "original_mbid", q.OriginalMBID, "candidates", 0)
		return core.TrackLabel{}, false, nil
	}
	return r.rerecordingOf(ctx, original)
}

func (r *rerecordingFinder) rerecordingOf(ctx context.Context, original core.RecordingDetail) (core.TrackLabel, bool, error) {
	work, err := r.rerecording.WorkRecordings(ctx, original.MBID)
	if err != nil {
		return core.TrackLabel{}, false, fmt.Errorf("rerecording work of %s: %w", original.MBID, err)
	}
	candidates := labelledRerecordings(original, work)
	details, err := r.releasedAfter(ctx, original, candidates)
	if err != nil {
		return core.TrackLabel{}, false, err
	}
	label, found := chooseRerecording(details)
	if !found {
		slog.InfoContext(ctx, "acquisition.rerecording_none", "original_mbid", original.MBID, "candidates", len(candidates))
		return core.TrackLabel{}, false, nil
	}
	slog.InfoContext(ctx, "acquisition.rerecording_found",
		"original_mbid", original.MBID, "rerecording_mbid", label.MBID, "candidates", len(candidates))
	return label, true, nil
}

func chooseRerecording(details []core.RecordingDetail) (core.TrackLabel, bool) {
	if len(details) == 0 {
		return core.TrackLabel{}, false
	}
	return rerecordingLabel(preferredRerecording(details)), true
}

func labelledRerecordings(original core.RecordingDetail, work []core.WorkRecording) []core.WorkRecording {
	songTitle := music.StripVersionPhrases(music.TitleTokens(original.Title))
	var kept []core.WorkRecording
	for _, rec := range work {
		if rec.MBID == original.MBID || rec.Live || !sameLeadArtist(rec.ArtistIDs, original.ArtistIDs) {
			continue
		}
		if title, ok := rerecordingSongTitle(rec); ok && slices.Equal(title, songTitle) {
			kept = append(kept, rec)
		}
	}
	return kept
}

func sameLeadArtist(a, b []core.MBID) bool {
	return len(a) > 0 && len(b) > 0 && a[0] == b[0]
}

func rerecordingSongTitle(rec core.WorkRecording) ([]string, bool) {
	title, inTitle := music.StripRerecordingPhrases(music.TitleTokens(rec.Title))
	disambiguation, inDisambiguation := music.StripRerecordingPhrases(music.TitleTokens(rec.Disambiguation))
	if !inTitle && !inDisambiguation {
		return nil, false
	}
	if vetoed(title) || vetoed(disambiguation) {
		return nil, false
	}
	return music.StripVersionPhrases(title), true
}

func vetoed(tokens []string) bool {
	return slices.ContainsFunc(music.MatchVersionPhrases(tokens), func(e music.VersionPhrase) bool { return e.Veto })
}

func (r *rerecordingFinder) releasedAfter(ctx context.Context, original core.RecordingDetail, candidates []core.WorkRecording) ([]core.RecordingDetail, error) {
	var kept []core.RecordingDetail
	for _, rec := range candidates[:min(len(candidates), maxRerecordingLookups)] {
		detail, found, err := r.rerecording.RecordingDetail(ctx, rec.MBID)
		if err != nil {
			return nil, fmt.Errorf("rerecording candidate %s: %w", rec.MBID, err)
		}
		if found && releasedLaterOfficially(original, detail) {
			kept = append(kept, detail)
		}
	}
	return kept, nil
}

func releasedLaterOfficially(original, candidate core.RecordingDetail) bool {
	if candidate.FirstReleaseDate <= original.FirstReleaseDate {
		return false
	}
	_, official := earliestOfficialRelease(candidate.Releases)
	return official
}

func earliestOfficialRelease(releases []core.RecordingRelease) (core.RecordingRelease, bool) {
	var earliest core.RecordingRelease
	found := false
	for _, rel := range releases {
		if !rel.IsOfficial {
			continue
		}
		if !found || releaseDateBefore(rel.Date, earliest.Date) {
			earliest, found = rel, true
		}
	}
	return earliest, found
}

func releaseDateBefore(a, b string) bool {
	if a == "" || b == "" {
		return b == "" && a != ""
	}
	return a < b
}

func preferredRerecording(details []core.RecordingDetail) core.RecordingDetail {
	ranked := slices.Clone(details)
	if len(ranked) == 0 {
		return core.RecordingDetail{}
	}
	slices.SortStableFunc(ranked, func(a, b core.RecordingDetail) int {
		hasA, hasB := len(a.ISRCs) > 0, len(b.ISRCs) > 0
		if hasA && !hasB {
			return -1
		}
		if hasB && !hasA {
			return 1
		}
		return cmp.Compare(a.FirstReleaseDate, b.FirstReleaseDate)
	})
	return ranked[0]
}

func rerecordingLabel(detail core.RecordingDetail) core.TrackLabel {
	release, _ := earliestOfficialRelease(detail.Releases)
	label := core.TrackLabel{
		MBID:     detail.MBID,
		Title:    detail.Title,
		Album:    release.Title,
		Year:     releaseYear(release.Date),
		Duration: detail.Duration,
	}
	if len(detail.ISRCs) > 0 {
		label.ISRC = detail.ISRCs[0]
	}
	return label
}

const yearDigits = 4

func releaseYear(date string) int {
	if len(date) < yearDigits {
		return 0
	}
	year, err := strconv.Atoi(date[:yearDigits])
	if err != nil {
		return 0
	}
	return year
}

package recording

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"cmp"
	"slices"
	"strconv"
)

func LabelledRerecordings(original core.RecordingDetail, work []core.WorkRecording) []core.WorkRecording {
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

type RerecordingCandidate struct {
	Original  core.RecordingDetail
	Candidate core.RecordingDetail
}

func (c RerecordingCandidate) ReleasedLaterOfficially() bool {
	if c.Candidate.FirstReleaseDate <= c.Original.FirstReleaseDate {
		return false
	}
	_, official := earliestOfficialRelease(c.Candidate.Releases)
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

func ChooseRerecording(details []core.RecordingDetail) (core.TrackLabel, bool) {
	if len(details) == 0 {
		return core.TrackLabel{}, false
	}
	return rerecordingLabel(preferredRerecording(details)), true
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

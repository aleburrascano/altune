package recording

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"slices"
	"strings"
)

func FromSearch(results []music.RecordingIdentity, q music.RecordingIdentity) core.ResolvedRecording {
	best, ok := pickRecording(results, q)
	if !ok {
		return core.ResolvedRecording{}
	}
	return toIdentity(best)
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

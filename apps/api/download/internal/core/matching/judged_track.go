package matching

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"cmp"
	"fmt"
)

type JudgedTrack struct {
	Title           string
	Artist          string
	ISRC            core.ISRC
	CatalogLength   music.TrackLength
	RecordingLength music.TrackLength
	Identity        core.ResolvedRecording
}

type JudgedSource struct {
	Kind  core.SourceKind
	Title string
}

func CandidateSourceOf(trackArtist string, candidate core.AudioCandidate) JudgedSource {
	return JudgedSource{Kind: SourceKindOf(candidate, ChannelClassOf(trackArtist, candidate)), Title: candidate.Title}
}

func StoredSourceOf(track *core.TrackSnapshot, stored core.AcquisitionEvidence) JudgedSource {
	kind := cmp.Or(stored.SourceKind, core.FanUpload)
	if track.AudioSourceURL == nil || *track.AudioSourceURL == "" {
		kind = core.UserUpload
	}
	return JudgedSource{Kind: kind, Title: stored.SourceTitle}
}

func (t JudgedTrack) Input(audio AudioEvidence, source JudgedSource) VerdictInput {
	audio.RequireVersionFacts = true
	return VerdictInput{
		Identity:       t.Evidence(),
		Audio:          audio,
		Source:         SourceEvidence{Kind: source.Kind},
		CandidateTitle: source.Title,
	}
}

func (t JudgedTrack) Evidence() IdentityEvidence {
	return IdentityEvidence{
		Version:        t.Version(),
		ISRC:           core.PreferredISRC(t.ISRC, t.Identity),
		MBID:           t.Identity.MBID,
		MergedMBIDs:    t.Identity.MBIDs,
		Doubted:        t.Identity.ReferenceDoubted,
		CatalogSeconds: map[string]float64{"catalog": t.CatalogLength.Seconds(), "recording": t.RecordingLength.Seconds()},
		Title:          t.Title,
		Artist:         t.Artist,
	}
}

func (t JudgedTrack) Version() IdentityVersion {
	return IdentityVersion(fmt.Sprintf("mbid=%s;isrc=%s;doubted=%t", t.Identity.MBID, core.PreferredISRC(t.ISRC, t.Identity), t.Identity.ReferenceDoubted))
}

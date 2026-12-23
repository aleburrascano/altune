package recording

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"math"
)

func Pinned(pin core.MBID, facts core.RecordingFacts) core.ResolvedRecording {
	identity := core.ResolvedRecording{MBID: pin, MBIDs: []core.MBID{pin}, Duration: facts.Duration}
	if len(facts.ISRCs) == 1 {
		identity.ISRC = facts.ISRCs[0]
	}
	return identity
}

type ISRCFacts struct {
	Searched      core.ResolvedRecording
	CatalogLength music.TrackLength
	ISRC          core.ISRC
	Registered    []core.ISRCRecording
}

type AnchorOutcome int

const (
	AnchorUnknown AnchorOutcome = iota
	AnchorNoRecordings
	AnchorConfirmed
	AnchorAmbiguous
	AnchorAdopted
)

type Anchoring struct {
	Identity              core.ResolvedRecording
	Outcome               AnchorOutcome
	CatalogLengthConflict bool
}

func Anchor(f ISRCFacts) Anchoring {
	identity := f.Searched
	lengthDisagrees := durationDisagrees(f.CatalogLength, identity.Duration)
	identity.ReferenceDoubted = lengthDisagrees
	if len(f.Registered) == 0 {
		return Anchoring{Identity: withReferenceSet(identity, identity.MBID, nil), Outcome: AnchorNoRecordings}
	}
	if !isrcRegistersMBID(f.Registered, identity.MBID) {
		return anchorToMismatchedISRC(f, identity)
	}
	identity.ReferenceDoubted = false
	return Anchoring{Identity: withReferenceSet(identity, identity.MBID, f.Registered), Outcome: AnchorConfirmed, CatalogLengthConflict: lengthDisagrees}
}

func anchorToMismatchedISRC(f ISRCFacts, identity core.ResolvedRecording) Anchoring {
	identity.ReferenceDoubted = identity.ReferenceDoubted || identity.MBID != ""
	chosen, ok := closestRecording(f.Registered, expectedLength(f.CatalogLength, identity.Duration))
	if !ok {
		return Anchoring{Identity: withReferenceSet(identity, identity.MBID, f.Registered), Outcome: AnchorAmbiguous}
	}
	anchored := adoptRecording(identity, f.ISRC, chosen)
	return Anchoring{Identity: withReferenceSet(anchored, anchored.MBID, f.Registered), Outcome: AnchorAdopted}
}

func isrcRegistersMBID(recordings []core.ISRCRecording, mbid core.MBID) bool {
	for _, rec := range recordings {
		if rec.MBID == mbid {
			return true
		}
	}
	return false
}

func withReferenceSet(identity core.ResolvedRecording, mbid core.MBID, recordings []core.ISRCRecording) core.ResolvedRecording {
	identity.MBIDs = ReferenceSet(mbid, recordings)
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

func ReferenceSet(mbid core.MBID, recordings []core.ISRCRecording) []core.MBID {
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

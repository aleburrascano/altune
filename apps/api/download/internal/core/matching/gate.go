package matching

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"errors"
	"fmt"
)

var ErrNotAnUpgrade = errors.New("the new file does not grade strictly above the current one")

type ReplacementGate struct {
	Current core.Grade

	Stored    core.SourceFormat
	FloorKbps int

	CatalogLength music.TrackLength
	StoredLength  music.TrackLength
}

func (g ReplacementGate) Admit(candidate core.Grade) error {
	if g.Current == "" {
		return nil
	}
	if !candidate.Beats(g.Current) {
		return fmt.Errorf("%w: %s against %s", ErrNotAnUpgrade, candidate, g.Current)
	}
	return nil
}

func (g ReplacementGate) AdmitFetched(candidate core.Grade, fetched core.SourceFormat, fetchedLength music.TrackLength) error {
	if g.betterStreamOfSameGrade(candidate, fetched) || g.fitsCatalogLengthOfSameGrade(candidate, fetchedLength) {
		return nil
	}
	return g.Admit(candidate)
}

func (g ReplacementGate) RefetchesCurrentSource() bool {
	return g.Current.IsKnown() && g.Stored.IsLowBitrate(g.FloorKbps)
}

func (g ReplacementGate) betterStreamOfSameGrade(candidate core.Grade, fetched core.SourceFormat) bool {
	return g.RefetchesCurrentSource() &&
		candidate == g.Current &&
		!fetched.IsLowBitrate(g.FloorKbps) &&
		fetched.Kbps > g.Stored.Kbps
}

func (g ReplacementGate) fitsCatalogLengthOfSameGrade(candidate core.Grade, fetchedLength music.TrackLength) bool {
	return g.Current.IsKnown() &&
		candidate == g.Current &&
		g.CatalogLength.Known() &&
		g.StoredLength.Known() &&
		fetchedLength.Known() &&
		!g.CatalogLength.SameRecording(g.StoredLength) &&
		g.CatalogLength.SameRecording(fetchedLength)
}

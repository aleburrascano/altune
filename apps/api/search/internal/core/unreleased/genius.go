package unreleased

import (
	"altune/api/search/internal/core"
	"time"
)

const (
	BudgetFloor = 3000
	MaxDetails  = 500
	DetailsLast = 30 * 24 * time.Hour
)

type GeniusArtistID int

type GeniusSong struct {
	Song     Song
	Lead     GeniusArtistID
	Featured []GeniusArtistID
}

func CreditedSongs(listed []GeniusSong, artist GeniusArtistID) []Song { return nil }

type Detail struct {
	Released   bool
	Album      string
	AlbumCover string
	HasMedia   bool
	AudioLinks []core.AudioLink
}

type Budget struct {
	Remaining int
	Reset     time.Duration
	Known     bool
}

func PauseOf(b Budget, now time.Time) (time.Time, bool) { return time.Time{}, false }

package unreleased

import (
	"altune/api/search/internal/core"
	"regexp"
	"slices"
	"strings"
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

var (
	bracketedTagRe     = regexp.MustCompile(`[(\[]([^)\]]*)[)\]]`)
	translationMarkers = []string{
		"çeviri", "translation", "traducción", "tradução", "traduction",
		"übersetzung", "traduzione", "перевод", "翻訳", "번역",
	}
)

func CreditedSongs(listed []GeniusSong, artist GeniusArtistID) []Song {
	seen := map[core.GeniusID]bool{}
	var songs []Song
	for _, g := range listed {
		credited := g.Lead == artist || slices.Contains(g.Featured, artist)
		if !credited || seen[g.Song.Genius] || isTranslation(g.Song.Title) {
			continue
		}
		seen[g.Song.Genius] = true
		songs = append(songs, g.Song)
	}
	return songs
}

func isTranslation(title string) bool {
	for _, match := range bracketedTagRe.FindAllStringSubmatch(strings.ToLower(title), -1) {
		for _, marker := range translationMarkers {
			if strings.Contains(match[1], marker) {
				return true
			}
		}
	}
	return false
}

type Detail struct {
	Released   bool
	Album      string
	AlbumCover string
	HasMedia   bool
	AudioLinks []core.AudioLink
}

type Budget struct {
	Remaining int
	ResetAt   time.Time
	Known     bool
}

func PauseOf(b Budget, now time.Time) (time.Time, bool) {
	if !b.Known || b.Remaining >= BudgetFloor || !now.Before(b.ResetAt) {
		return time.Time{}, false
	}
	return b.ResetAt, true
}

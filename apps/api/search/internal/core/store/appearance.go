package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"slices"
	"time"
)

const AppearancesKept = 20

type AppleArtistID string

func (a AppleArtistID) Valid() bool { return digitsOnly(string(a)) }

type AppleCollectionID string

func (c AppleCollectionID) Valid() bool { return digitsOnly(string(c)) }

func digitsOnly(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

type AppearanceCandidate struct {
	Collection AppleCollectionID
	Title      string
	Lead       string
	Release    core.RecordType
}

type StoredAppearance struct {
	Candidate AppearanceCandidate
	Checked   Fetched
	Linked    bool
}

type StoredAppearances struct {
	Apple      AppleArtistID
	Checked    Fetched
	Candidates []StoredAppearance
}

const variousArtists = "Various Artists"

type AppleSong struct {
	Candidate AppearanceCandidate
	LeadApple AppleArtistID
}

func CandidatesOf(apple AppleArtistID, artistName string, songs []AppleSong) []AppearanceCandidate {
	var kept []AppearanceCandidate
	for _, s := range songs {
		song := s.Candidate
		if len(kept) == AppearancesKept {
			break
		}
		if !song.Collection.Valid() || song.Title == "" || song.Lead == "" {
			continue
		}
		if ownAlbum(s, apple, artistName) || find.SameArtist(song.Lead, variousArtists) {
			continue
		}
		if slices.ContainsFunc(kept, func(k AppearanceCandidate) bool { return sameCandidate(k, song) }) {
			continue
		}
		kept = append(kept, song)
	}
	return kept
}

func ownAlbum(song AppleSong, apple AppleArtistID, artistName string) bool {
	if song.LeadApple.Valid() {
		return song.LeadApple == apple
	}
	return find.SameArtist(song.Candidate.Lead, artistName)
}

func sameCandidate(a, b AppearanceCandidate) bool {
	return a.Collection == b.Collection || (find.SameTitle(a.Title, b.Title) && find.SameArtist(a.Lead, b.Lead))
}

func AppearanceDue(a StoredAppearance, now time.Time) bool {
	at, checked := a.Checked.At()
	if !checked {
		return true
	}
	last := UnknownLast
	if a.Linked {
		last = FactsLast
	}
	return now.Sub(at) >= last
}

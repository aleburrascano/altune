package store

import "altune/api/search/internal/core"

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

func CandidatesOf(artistName string, songs []AppearanceCandidate) []AppearanceCandidate {
	return nil
}

package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"time"
)

type Member struct {
	MusicBrainz core.MusicBrainzID
	Year        int
	Release     core.RecordType
	Cover       string
	ISRCs       []string
	Composers   []string
}

type Fact struct {
	MusicBrainz core.MusicBrainzID
	Year        int
	Release     core.RecordType
	Cover       string
	ISRCs       []string
	Composers   []string
}

type Recalled struct {
	Link    StoredLink
	Members []Member
}

func Merge(members []Member) (Fact, bool) {
	return Fact{}, false
}

func KeyOf(result find.Result) (Key, bool) {
	return Key{}, false
}

func KeysOf(copies find.Copies) []Key {
	return nil
}

func Enrich(copies find.Copies, recalled map[Key]Recalled, now time.Time) find.Copies {
	return copies
}

func WantedOf(slate find.Slate) []Wanted {
	return nil
}

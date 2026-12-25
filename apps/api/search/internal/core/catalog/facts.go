package catalog

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
)

func ReleaseTypeOf(primary string, secondary []string) core.RecordType {
	return core.RecordTypeUnknown
}

func LiveOf(secondary []string) bool {
	return false
}

func GenresOf(tags []store.Tag) []string {
	return nil
}

type Rating struct {
	Value int
	Votes int
	Known bool
}

func RatingOf(r Rating) store.Rating {
	return store.Rating{}
}

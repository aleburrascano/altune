package find

import (
	"altune/api/shared/music"
	"strings"
)

func OwnershipKeyOf(r Result) string {
	return music.TrackIdentityKey(r.Title, strings.Join(r.Artists, ", "))
}

func OwnResults(results []Result, saved map[string]Owned) []Result {
	return results
}

func Own(s Slate, saved map[string]Owned) Slate {
	return s
}

package find

import (
	"altune/api/shared/music"
	"slices"
	"strings"
)

func OwnershipKeyOf(r Result) string {
	return music.TrackIdentityKey(r.Title, strings.Join(r.Artists, ", "))
}

func ownResult(r Result, saved map[string]Owned) Result {
	if r.Kind != KindTrack {
		return r
	}
	if owned, ok := saved[OwnershipKeyOf(r)]; ok {
		r.Owned, r.Owns = owned, true
	}
	return r
}

func OwnResults(results []Result, saved map[string]Owned) []Result {
	out := slices.Clone(results)
	for i := range out {
		out[i] = ownResult(out[i], saved)
	}
	return out
}

func Own(s Slate, saved map[string]Owned) Slate {
	if s.Top != nil {
		top := ownResult(*s.Top, saved)
		s.Top = &top
	}
	sections := slices.Clone(s.Sections)
	for i := range sections {
		sections[i].Results = OwnResults(sections[i].Results, saved)
	}
	s.Sections = sections
	return s
}

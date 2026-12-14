package domain

import (
	"altune/api/shared/music"
	"slices"
)

type RecordingIndex map[string][]string

func (x RecordingIndex) Add(isrc, recording string) {
	code := music.CanonicalISRC(isrc)
	if code == "" || recording == "" || slices.Contains(x[code], recording) {
		return
	}
	x[code] = append(x[code], recording)
}

func (x RecordingIndex) BetweenAny(first, second []string) (same, known bool) {
	for _, isrc := range first {
		for _, other := range second {
			one, ok := x.Between(isrc, other)
			same, known = same || one, known || ok
		}
	}
	return same, known
}

func (x RecordingIndex) Between(isrc, other string) (same, known bool) {
	first, second := x[music.CanonicalISRC(isrc)], x[music.CanonicalISRC(other)]
	if len(first) == 0 || len(second) == 0 {
		return false, false
	}
	return slices.ContainsFunc(first, func(r string) bool { return slices.Contains(second, r) }), true
}

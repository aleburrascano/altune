package deezer

import (
	"altune/api/search/internal/core"
)

func mapDeezerChartItems(
	items []deezerItem,
	kind string,
) []core.SpellingHintsEntry {
	entries := make([]core.SpellingHintsEntry, 0, len(items))
	for i, item := range items {
		e := deezerChartEntry(item, kind, i)
		if e.Term == "" {
			continue
		}
		entries = append(entries, e)
	}
	return entries
}

func deezerChartEntry(
	item deezerItem,
	kind string,
	position int,
) core.SpellingHintsEntry {
	switch kind {
	case "artists":
		return core.SpellingHintsEntry{
			Term:       item.Name,
			Kind:       core.VocabKindArtist,
			Popularity: popularityOrPosition(item.NbFan, position),
		}
	case "albums":
		return core.SpellingHintsEntry{
			Term:       item.Title,
			Kind:       core.VocabKindAlbum,
			Popularity: popularityOrPosition(item.NbFan, position),
		}
	default:
		return core.SpellingHintsEntry{
			Term:       item.Title,
			Kind:       core.VocabKindTrack,
			Popularity: popularityOrPosition(item.Rank, position),
		}
	}
}

func popularityOrPosition(metric int64, position int) int64 {
	if metric > 0 {
		return metric
	}
	return int64(1000 - position)
}

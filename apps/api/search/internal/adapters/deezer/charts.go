package deezer

import (
	"altune/api/search/internal/domain"
)

func mapDeezerChartItems(
	items []deezerItem,
	kind string,
) []domain.SpellingHintsEntry {
	entries := make([]domain.SpellingHintsEntry, 0, len(items))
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
) domain.SpellingHintsEntry {
	switch kind {
	case "artists":
		return domain.SpellingHintsEntry{
			Term:       item.Name,
			Kind:       domain.VocabKindArtist,
			Popularity: popularityOrPosition(item.NbFan, position),
		}
	case "albums":
		return domain.SpellingHintsEntry{
			Term:       item.Title,
			Kind:       domain.VocabKindAlbum,
			Popularity: popularityOrPosition(item.NbFan, position),
		}
	default:
		return domain.SpellingHintsEntry{
			Term:       item.Title,
			Kind:       domain.VocabKindTrack,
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

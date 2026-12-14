package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
	"slices"
)

const lookupBatch = 500

func recordOf(rec domain.TrainingRecord) capture.Record {
	return capture.Record{
		Tap: capture.Tap{
			SearchID: string(rec.SearchID), QueryNorm: rec.Group, Kind: rec.Kind,
			Signature: rec.Signature, Position: rec.Position, TappedAt: rec.At,
		},
		Providers: rec.Providers,
		Facts:     factsOfStored(rec.Facts),
		Relevance: rec.Relevance,
	}
}

func pagesOf(stored []domain.TrainingPage) []capture.Page {
	pages := make([]capture.Page, 0, len(stored))
	for _, p := range stored {
		page := capture.Page{Seed: p.Seed, Partial: p.Partial, Facts: factsOfStored(p.Facts)}
		for _, l := range p.Listings {
			page.Listings = append(page.Listings, capture.Listing{Provider: string(l.Provider), Releases: l.Releases})
		}
		pages = append(pages, page)
	}
	return pages
}

func factsOfStored(stored map[string]domain.ItemFacts) map[string]capture.Fact {
	if len(stored) == 0 {
		return nil
	}
	facts := make(map[string]capture.Fact, len(stored))
	for key, item := range stored {
		fact := capture.Fact{ISRC: smallestOf(item.ISRCs), UPC: smallestOf(item.UPCs)}
		if len(item.ISRCs) > 1 {
			fact.ISRCs = item.ISRCs
		}
		facts[key] = fact
	}
	return facts
}

func collectISRCs(rec capture.Record, into map[string]bool) {
	for _, group := range rec.Providers {
		for _, result := range group {
			if result.ISRC != "" {
				into[result.ISRC] = true
			}
		}
	}
	for _, fact := range rec.Facts {
		for _, isrc := range append([]string{fact.ISRC}, fact.ISRCs...) {
			if isrc != "" {
				into[isrc] = true
			}
		}
	}
}

func readRecordings(ctx context.Context, reader ports.RecordingsReader, isrcs map[string]bool) (domain.RecordingIndex, error) {
	index := domain.RecordingIndex{}
	for batch := range slices.Chunk(sortedKeys(isrcs), lookupBatch) {
		part, err := reader.RecordingsOfISRCs(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("read the recordings of ISRCs: %w", err)
		}
		for isrc, mbids := range part {
			for _, mbid := range mbids {
				index.Add(isrc, mbid)
			}
		}
	}
	return index, nil
}

func smallestOf(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return slices.Min(values)
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

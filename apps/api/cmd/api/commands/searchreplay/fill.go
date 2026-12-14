package searchreplay

import (
	"altune/api/search"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

const musicBrainzProvider = "musicbrainz"

type FactCache struct {
	fetcher search.FactFetcher
	pacing  Pacing
	asked   map[search.SourceRef]Fact
	failed  int
}

func NewFactCache(fetcher search.FactFetcher, pacing Pacing) *FactCache {
	return &FactCache{fetcher: fetcher, pacing: pacing, asked: map[search.SourceRef]Fact{}}
}

func (c *FactCache) Failed() int { return c.failed }

func (c *FactCache) Facts(ctx context.Context, groups [][]search.SearchResult, report io.Writer) (map[string]Fact, error) {
	facts := map[string]Fact{}
	for _, ref := range search.MissingFacts(groups) {
		fact, err := c.factOf(ctx, ref, report)
		if err != nil {
			return nil, err
		}
		if !fact.Empty() {
			facts[string(ref.Provider)+":"+string(ref.ExternalID)] = fact
		}
	}
	return facts, nil
}

func (c *FactCache) factOf(ctx context.Context, ref search.SourceRef, report io.Writer) (Fact, error) {
	if fact, ok := c.asked[ref]; ok {
		return fact, nil
	}
	if err := ctx.Err(); err != nil {
		return Fact{}, fmt.Errorf("fill facts: %w", err)
	}
	fact := c.fetch(ctx, ref, report)
	if err := c.pacing.Stopped(); err != nil {
		return Fact{}, err
	}
	c.asked[ref] = fact
	return fact, nil
}

func (c *FactCache) fetch(ctx context.Context, ref search.SourceRef, report io.Writer) Fact {
	found, err := c.fetcher.Fetch(ctx, ref)
	if err != nil {
		c.failed++
		_, _ = fmt.Fprintf(report, "search-replay-facts: %s:%s %s: %v\n", ref.Provider, ref.ExternalID, ref.Kind, err)
		return Fact{}
	}
	fact := Fact{ISRC: smallest(found.ISRCs), UPC: smallest(found.UPCs)}
	if string(ref.Provider) == musicBrainzProvider && len(found.ISRCs) > 1 {
		fact.ISRCs = found.ISRCs
	}
	return fact
}

func smallest(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return slices.Min(values)
}

func (c *FactCache) FillCapture(ctx context.Context, in io.Reader, out, report io.Writer) (int, error) {
	var records []Record
	records, err := search.ReadReplayRecords(in)
	if err != nil {
		return 0, fmt.Errorf("read the capture: %w", err)
	}
	enc := json.NewEncoder(out)
	for i, rec := range records {
		facts, err := c.Facts(ctx, rec.Providers, report)
		if err != nil {
			return i, err
		}
		if len(facts) > 0 {
			rec.Facts = facts
		}
		if err := enc.Encode(rec); err != nil {
			return i, fmt.Errorf("write record: %w", err)
		}
	}
	return len(records), nil
}

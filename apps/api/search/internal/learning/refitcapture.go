package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type capturer struct {
	d RefitDeps
}

var errLaneClosed = errors.New("refit: a host closed its background lane")

type answerStatus int

const (
	answered answerStatus = iota
	incomplete
)

var tappedKinds = domain.ResultKindSet{domain.ResultKindTrack: true, domain.ResultKindAlbum: true, domain.ResultKindArtist: true}

func (r capturer) collect(ctx context.Context, taps []domain.Tap) ([]capture.Record, int, error) {
	ordered := slices.Clone(taps)
	slices.SortFunc(ordered, func(a, b domain.Tap) int { return a.At.Compare(b.At) })
	records := make([]capture.Record, 0, len(ordered))
	skipped := 0
	for _, tap := range ordered {
		groups, status, err := r.answersFor(ctx, tap.QueryNorm)
		if err != nil {
			return nil, skipped, err
		}
		if status == incomplete {
			skipped++
			continue
		}
		records = append(records, capture.Record{
			Tap: capture.Tap{
				SearchID: string(tap.SearchID), QueryNorm: tap.QueryNorm, Kind: tap.Kind,
				Signature: tap.Signature, Position: tap.Position, TappedAt: tap.At,
			},
			Providers: groups,
		})
	}
	return records, skipped, nil
}

func (r capturer) answersFor(ctx context.Context, queryNorm string) ([][]domain.SearchResult, answerStatus, error) {
	text := domain.SearchText(queryNorm)
	var groups [][]domain.SearchResult
	for _, provider := range r.d.Providers {
		results, status, err := r.ask(ctx, provider, text)
		if err != nil || status == incomplete {
			return nil, status, err
		}
		if len(results) > 0 {
			groups = append(groups, results)
		}
	}
	return groups, answered, nil
}

func (r capturer) ask(ctx context.Context, provider ports.SearchProvider, text string) ([]domain.SearchResult, answerStatus, error) {
	for attempt := range r.d.Settings.BusyAttempts {
		if err := r.pauseBefore(ctx, attempt); err != nil {
			return nil, incomplete, err
		}
		results, err := r.callOnce(ctx, provider, text)
		switch {
		case err == nil:
			return results, answered, nil
		case r.d.Lane.Closed(err):
			return nil, incomplete, errLaneClosed
		case !r.d.Lane.Refused(err):
			return nil, incomplete, ctx.Err()
		}
	}
	return nil, incomplete, ctx.Err()
}

func (r capturer) pauseBefore(ctx context.Context, attempt int) error {
	if attempt == 0 {
		return nil
	}
	if err := r.d.Sleep(ctx, r.d.Settings.BusyPause); err != nil {
		return fmt.Errorf("wait for spare capacity: %w", err)
	}
	return nil
}

func (r capturer) callOnce(ctx context.Context, provider ports.SearchProvider, text string) ([]domain.SearchResult, error) {
	callCtx, cancel := context.WithTimeout(r.d.Lane.Enter(ctx), r.d.Settings.CallTimeout)
	defer cancel()
	results, err := provider.Search(callCtx, text, tappedKinds)
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", provider.Name(), err)
	}
	return results, nil
}

const lookupBatch = 500

func (r capturer) enrich(ctx context.Context, records []capture.Record) (domain.RecordingIndex, error) {
	found, err := r.readFacts(ctx, records)
	if err != nil {
		return nil, err
	}
	isrcs := map[string]bool{}
	for i := range records {
		records[i].Facts = factsOf(records[i].Providers, found)
		collectISRCs(records[i], isrcs)
	}
	return r.readRecordings(ctx, isrcs)
}

func (r capturer) readFacts(ctx context.Context, records []capture.Record) (map[domain.SourceRef]domain.ItemFacts, error) {
	refs := map[domain.SourceRef]bool{}
	for _, rec := range records {
		for _, ref := range domain.MissingFacts(rec.Providers) {
			refs[ref] = true
		}
	}
	found := map[domain.SourceRef]domain.ItemFacts{}
	for batch := range slices.Chunk(sortedRefs(refs), lookupBatch) {
		part, err := r.d.Facts.FactsFor(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("read the item facts: %w", err)
		}
		for ref, facts := range part {
			found[ref] = facts
		}
	}
	return found, nil
}

func (r capturer) readRecordings(ctx context.Context, isrcs map[string]bool) (domain.RecordingIndex, error) {
	index := domain.RecordingIndex{}
	for batch := range slices.Chunk(sortedKeys(isrcs), lookupBatch) {
		part, err := r.d.Recordings.RecordingsOfISRCs(ctx, batch)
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

func factsOf(groups [][]domain.SearchResult, found map[domain.SourceRef]domain.ItemFacts) map[string]capture.Fact {
	facts := map[string]capture.Fact{}
	for _, ref := range domain.MissingFacts(groups) {
		item, ok := found[ref]
		if !ok || item.Empty() {
			continue
		}
		fact := capture.Fact{ISRC: smallestOf(item.ISRCs), UPC: smallestOf(item.UPCs)}
		if ref.Provider == domain.ProviderMusicBrainz && len(item.ISRCs) > 1 {
			fact.ISRCs = item.ISRCs
		}
		facts[string(ref.Provider)+":"+string(ref.ExternalID)] = fact
	}
	if len(facts) == 0 {
		return nil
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

func smallestOf(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return slices.Min(values)
}

func sortedRefs(set map[domain.SourceRef]bool) []domain.SourceRef {
	refs := make([]domain.SourceRef, 0, len(set))
	for ref := range set {
		refs = append(refs, ref)
	}
	slices.SortFunc(refs, func(a, b domain.SourceRef) int {
		return strings.Compare(refKey(a), refKey(b))
	})
	return refs
}

func refKey(ref domain.SourceRef) string {
	return ref.Provider.String() + "\x00" + string(ref.ExternalID) + "\x00" + ref.Kind.String()
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

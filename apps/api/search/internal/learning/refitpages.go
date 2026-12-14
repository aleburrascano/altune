package learning

import (
	"altune/api/search/internal/domain"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type pageCapturer struct {
	d CaptureDeps
}

type artistSeed struct {
	text     string
	provider domain.Provider
	id       string
	known    map[domain.Provider]string
	at       time.Time
}

func tappedLinks(rec domain.TrainingRecord) map[domain.Provider]string {
	links := map[domain.Provider]string{}
	for _, group := range rec.Providers {
		for _, r := range group {
			if r.Kind == domain.ResultKindArtist && domain.ResultSignature(r) == rec.Signature {
				addLinks(links, r.Sources)
			}
		}
	}
	return links
}

func addLinks(into map[domain.Provider]string, sources []domain.ProviderLink) {
	for _, link := range sources {
		if link.ExternalID != "" {
			into[link.Provider] = string(link.ExternalID)
		}
	}
}

func artistSeedOf(rec domain.TrainingRecord) (artistSeed, bool) {
	links := tappedLinks(rec)
	if len(links) == 0 {
		return artistSeed{}, false
	}
	providers := make([]domain.Provider, 0, len(links))
	for p := range links {
		providers = append(providers, p)
	}
	slices.SortFunc(providers, func(a, b domain.Provider) int { return strings.Compare(string(a), string(b)) })
	first := providers[0]
	known := map[domain.Provider]string{}
	for _, p := range providers[1:] {
		known[p] = links[p]
	}
	return artistSeed{text: string(first) + ":" + links[first], provider: first, id: links[first], known: known, at: rec.At}, true
}

func (p pageCapturer) seeds(ctx context.Context) ([]artistSeed, error) {
	stored, err := p.d.Training.Records(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the training records: %w", err)
	}
	have, err := p.d.Training.CapturedSeeds(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the captured page seeds: %w", err)
	}
	var wanted []artistSeed
	for _, rec := range stored {
		if rec.Label != domain.TrainingLabelTap || rec.Kind != domain.ResultKindArtist.String() {
			continue
		}
		seed, ok := artistSeedOf(rec)
		if !ok || have[seed.text] {
			continue
		}
		have[seed.text] = true
		wanted = append(wanted, seed)
	}
	return wanted, nil
}

func (p pageCapturer) run(ctx context.Context, sum *captureSummary) error {
	wanted, err := p.seeds(ctx)
	if err != nil {
		return err
	}
	for _, seed := range wanted {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("capture stopped: %w", err)
		}
		page, ok, err := p.page(ctx, seed)
		if errors.Is(err, errLaneClosed) {
			sum.stopped = true
			return nil
		}
		if err != nil {
			return err
		}
		if !ok {
			sum.pagesSkipped++
			continue
		}
		if err := p.d.Training.AddPages(ctx, []domain.TrainingPage{page}); err != nil {
			return fmt.Errorf("store the training page: %w", err)
		}
		sum.pages++
	}
	return nil
}

func (p pageCapturer) page(ctx context.Context, seed artistSeed) (domain.TrainingPage, bool, error) {
	callCtx, cancel := context.WithTimeout(p.d.Lane.Enter(ctx), p.d.CallTimeout)
	defer cancel()
	listings, partial, askErr := p.d.Lister.ReleaseListings(callCtx, seed.provider, seed.id, seed.known)
	if askErr != nil && ctx.Err() == nil && p.d.Lane.Closed(askErr) {
		return domain.TrainingPage{}, false, errLaneClosed
	}
	if partial || len(listings) == 0 || !listsSeed(listings, seed.provider) {
		return domain.TrainingPage{}, false, nil
	}
	groups := make([][]domain.SearchResult, 0, len(listings))
	for _, l := range listings {
		groups = append(groups, l.Releases)
	}
	refs := map[domain.SourceRef]bool{}
	for _, ref := range domain.MissingFacts(groups) {
		refs[ref] = true
	}
	found, err := readFacts(ctx, p.d.Facts, refs)
	if err != nil {
		return domain.TrainingPage{}, false, err
	}
	return domain.TrainingPage{Seed: seed.text, Listings: listings, Facts: factsAmong(groups, found), At: seed.at}, true, nil
}

func listsSeed(listings []domain.ReleaseListing, provider domain.Provider) bool {
	return slices.ContainsFunc(listings, func(l domain.ReleaseListing) bool { return l.Provider == provider && len(l.Releases) > 0 })
}

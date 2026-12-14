package discographyreplay

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxSeedLineBytes = 64 << 10

var (
	errLineFailed = errors.New("a line wrote no page")
	errNoSeeds    = errors.New("discography-replay: the input holds no provider:id lines")
)

type Listing struct {
	Provider string                `json:"provider"`
	Releases []search.SearchResult `json:"releases"`
}

type Page struct {
	Seed     string    `json:"seed"`
	Partial  bool      `json:"partial,omitempty"`
	Listings []Listing `json:"listings"`

	Facts map[string]searchreplay.Fact `json:"facts,omitempty"`
}

func (p *Page) Validate() error {
	if p.Seed == "" {
		return errors.New("not an artist page: it has no seed")
	}
	seedProvider, _, _ := strings.Cut(strings.Fields(p.Seed)[0], ":")
	for _, l := range p.Listings {
		if l.Provider == seedProvider && len(l.Releases) > 0 {
			return nil
		}
	}
	return fmt.Errorf("the %s listing of the seed holds no releases, so the provider failed or refused: the page would corrupt the score", seedProvider)
}

type Lister interface {
	ReleaseListings(ctx context.Context, provider, externalID string, known map[string]string) ([]search.ReleaseListing, bool)
}

type Deps struct {
	Lister   Lister
	Names    Namer
	Searcher Searcher
	Pacing   searchreplay.Pacing
	Facts    *searchreplay.FactCache
}

type seed struct {
	text     string
	provider string
	id       string
	known    map[string]string
}

func Capture(ctx context.Context, deps Deps, in io.Reader, out, report io.Writer) (int, error) {
	seeds, err := readSeeds(in)
	if err != nil {
		return 0, err
	}
	enc := json.NewEncoder(out)
	failed := 0
	for i, s := range seeds {
		if err := deps.Pacing.Before(ctx, i); err != nil {
			return i - failed, fmt.Errorf("discography-replay: %w", err)
		}
		page, err := capturePage(ctx, deps, s, report)
		if errors.Is(err, errLineFailed) {
			_, _ = fmt.Fprintf(report, "discography-replay: %s wrote no page: %v\n", s.text, err)
			failed++
			continue
		}
		if err != nil {
			return i - failed, err
		}
		if err := enc.Encode(page); err != nil {
			return i - failed, fmt.Errorf("write page: %w", err)
		}
	}
	if failed > 0 {
		return len(seeds) - failed, fmt.Errorf("discography-replay: %w: %d of %d lines wrote no page, rerun those lines", errLineFailed, failed, len(seeds))
	}
	return len(seeds), nil
}

func capturePage(ctx context.Context, deps Deps, s seed, report io.Writer) (Page, error) {
	if len(s.known) == 0 {
		s.known = findKnownIDs(ctx, deps, s, report)
	}
	listings, partial := deps.Lister.ReleaseListings(ctx, s.provider, s.id, s.known)
	if err := deps.Pacing.Stopped(); err != nil {
		return Page{}, fmt.Errorf("discography-replay: %w", err)
	}
	page := Page{Seed: s.text, Partial: partial, Listings: make([]Listing, 0, len(listings))}
	releases := make([][]search.SearchResult, 0, len(listings))
	for _, l := range listings {
		page.Listings = append(page.Listings, Listing{Provider: string(l.Provider), Releases: l.Releases})
		releases = append(releases, l.Releases)
	}
	if err := page.Validate(); err != nil {
		return Page{}, fmt.Errorf("%w: %w", errLineFailed, err)
	}
	if err := fillPageFacts(ctx, deps, &page, releases, report); err != nil {
		return Page{}, err
	}
	return page, nil
}

func fillPageFacts(ctx context.Context, deps Deps, page *Page, releases [][]search.SearchResult, report io.Writer) error {
	if deps.Facts == nil {
		return nil
	}
	facts, err := deps.Facts.Facts(ctx, releases, report)
	if err != nil {
		return fmt.Errorf("discography-replay: %w", err)
	}
	page.Facts = facts
	return nil
}

func findKnownIDs(ctx context.Context, deps Deps, s seed, report io.Writer) map[string]string {
	known, err := discoverKnownIDs(ctx, deps, s)
	if err != nil {
		_, _ = fmt.Fprintf(report, "discography-replay: %s:%s found no known ids: %v\n", s.provider, s.id, err)
		return nil
	}
	_, _ = fmt.Fprintf(report, "discography-replay: %s:%s found %d known ids\n", s.provider, s.id, len(known))
	return known
}

func readSeeds(in io.Reader) ([]seed, error) {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, maxSeedLineBytes), maxSeedLineBytes)
	var seeds []seed
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		s, err := parseSeed(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		seeds = append(seeds, s)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if len(seeds) == 0 {
		return nil, errNoSeeds
	}
	return seeds, nil
}

func parseSeed(text string) (seed, error) {
	s := seed{text: text, known: map[string]string{}}
	for i, pair := range strings.Fields(text) {
		provider, id, ok := strings.Cut(pair, ":")
		if !ok || provider == "" || id == "" {
			return seed{}, fmt.Errorf("want provider:id, got %q", pair)
		}
		if i == 0 {
			s.provider, s.id = provider, id
			continue
		}
		s.known[provider] = id
	}
	return s, nil
}

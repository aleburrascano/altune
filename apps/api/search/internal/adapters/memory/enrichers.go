package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
)

type DeezerEnricher struct {
	ResolvedID string
	Enrichment core.DeezerEnrichment
	ResolveErr error
	LookupErr  error

	Resolves   int
	Lookups    int
	LastKind   core.ResultKind
	LastArtist string
	LastTitle  string
}

var _ ports.DeezerEnricher = (*DeezerEnricher)(nil)

func (f *DeezerEnricher) ResolveID(_ context.Context, kind core.ResultKind, artist, title string) (string, error) {
	f.Resolves++
	f.LastKind = kind
	f.LastArtist = artist
	f.LastTitle = title
	if f.ResolveErr != nil {
		return "", f.ResolveErr
	}
	return f.ResolvedID, nil
}

func (f *DeezerEnricher) Lookup(context.Context, core.ResultKind, string) (core.DeezerEnrichment, error) {
	f.Lookups++
	if f.LookupErr != nil {
		return core.EmptyDeezerEnrichment(), f.LookupErr
	}
	return f.Enrichment, nil
}

type LyricsProvider struct {
	ResolvedID string
	Lyrics     core.DeezerLyrics
	ResolveErr error
	LookupErr  error

	Resolves   int
	Lookups    int
	LastArtist string
	LastTitle  string
}

var _ ports.LyricsProvider = (*LyricsProvider)(nil)

func (f *LyricsProvider) ResolveTrackID(_ context.Context, artist, title string) (string, error) {
	f.Resolves++
	f.LastArtist = artist
	f.LastTitle = title
	if f.ResolveErr != nil {
		return "", f.ResolveErr
	}
	return f.ResolvedID, nil
}

func (f *LyricsProvider) Lookup(context.Context, string) (core.DeezerLyrics, error) {
	f.Lookups++
	if f.LookupErr != nil {
		return core.EmptyDeezerLyrics(), f.LookupErr
	}
	return f.Lyrics, nil
}

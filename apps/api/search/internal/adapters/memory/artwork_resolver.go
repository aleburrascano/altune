package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"sync/atomic"
)

type ArtworkLookup struct {
	URL string
	Err error

	calls int32
}

var (
	_ ports.ArtworkLookup        = (*ArtworkLookup)(nil)
	_ ports.TaggingArtworkLookup = (*ArtworkLookup)(nil)
)

func (r *ArtworkLookup) Calls() int {
	return int(atomic.LoadInt32(&r.calls))
}

func (r *ArtworkLookup) Resolve(_ context.Context, _ core.ResultKind, _, _, _ string) (string, error) {
	atomic.AddInt32(&r.calls, 1)
	return r.URL, r.Err
}

func (r *ArtworkLookup) ArtworkSource() core.Provider { return "" }

func (r *ArtworkLookup) ResolveTagged(_ context.Context, _ core.ResultKind, _, _, _ string) (string, core.Provider, error) {
	atomic.AddInt32(&r.calls, 1)
	return r.URL, "", r.Err
}

func (r *ArtworkLookup) ResolveWithIdentityTagged(_ context.Context, _ core.ResultKind, _, _ string, _ ports.ArtworkIdentity) (string, core.Provider, error) {
	return "", "", nil
}

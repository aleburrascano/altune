package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
)

type NoLookup struct{}

func (NoLookup) ResolveTagged(context.Context, core.ResultKind, string, string, string) (string, core.Provider, error) {
	return "", "", nil
}

func (NoLookup) ResolveWithIdentityTagged(context.Context, core.ResultKind, string, string, ports.ArtworkIdentity) (string, core.Provider, error) {
	return "", "", nil
}

type NoArtworkCache struct{}

func (NoArtworkCache) Get(context.Context, core.ResultKind, string, string, string) (string, core.Provider, bool, error) {
	return "", "", false, nil
}

func (NoArtworkCache) Set(context.Context, core.ResultKind, string, string, string, string, core.Provider, ports.ArtworkConfidence) error {
	return nil
}

type NoArtworkMBIDIndex struct{}

func (NoArtworkMBIDIndex) LookupMBID(context.Context, core.ResultKind, string) (string, bool) {
	return "", false
}

func (NoArtworkMBIDIndex) RememberMBID(context.Context, core.ResultKind, string, string) error {
	return nil
}

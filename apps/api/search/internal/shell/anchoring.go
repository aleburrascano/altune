package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"fmt"
	"log/slog"
)

type albumGroupsFetch func(ctx context.Context, identity ResolvedArtistIdentity) []core.ReleaseGroup

type Anchoring interface {
	verifyGroups(ctx context.Context, identity ResolvedArtistIdentity, groups []core.ReleaseGroup) (out []core.ReleaseGroup, anchorFailed bool)
	dropMixedPageTracks(ctx context.Context, identity ResolvedArtistIdentity, trackGroups []core.ReleaseGroup, albumGroups albumGroupsFetch) []core.ReleaseGroup
}

type NoAnchoring struct{}

func (NoAnchoring) verifyGroups(_ context.Context, _ ResolvedArtistIdentity, groups []core.ReleaseGroup) ([]core.ReleaseGroup, bool) {
	return groups, false
}

func (NoAnchoring) dropMixedPageTracks(_ context.Context, _ ResolvedArtistIdentity, trackGroups []core.ReleaseGroup, _ albumGroupsFetch) []core.ReleaseGroup {
	return trackGroups
}

type MusicBrainzAnchoring struct {
	anchor  ports.MusicBrainzDiscographyAnchor
	breaker *CircuitBreaker
}

func NewMusicBrainzAnchoring(anchor ports.MusicBrainzDiscographyAnchor, breaker *CircuitBreaker) (*MusicBrainzAnchoring, error) {
	if err := requireCollaborators("the MusicBrainz anchoring",
		collaborator{"a MusicBrainz discography anchor", anchor == nil},
		collaborator{"a circuit breaker", breaker == nil},
	); err != nil {
		return nil, err
	}
	return &MusicBrainzAnchoring{anchor: anchor, breaker: breaker}, nil
}

func (a *MusicBrainzAnchoring) releaseGroupTitles(ctx context.Context, mbid string) ([]string, error) {
	r0, err := GuardedFetch(ctx, a.breaker, core.ProviderMusicBrainz, func() ([]string, error) {
		return a.anchor.ReleaseGroupTitles(ctx, mbid)
	})
	if err != nil {
		return r0, fmt.Errorf("guarded fetch: %w", err)
	}
	return r0, nil
}

func (a *MusicBrainzAnchoring) verifyGroups(ctx context.Context, identity ResolvedArtistIdentity, groups []core.ReleaseGroup) ([]core.ReleaseGroup, bool) {
	if identity.MBID == "" {
		return groups, false
	}
	titles, err := a.releaseGroupTitles(ctx, identity.MBID)
	if err != nil && ctx.Err() != nil {
		return groups, false
	}
	if err != nil {
		slog.WarnContext(ctx, "artist_albums.mb_anchor_failed", "mbid", identity.MBID, logging.KeyError, redact.Secrets(err.Error()))
		return groups, true
	}
	if len(titles) == 0 {
		return groups, false
	}
	return core.FilterGroupsByMBAnchor(core.NormalizeTitleSet(titles), groups), false
}

func (a *MusicBrainzAnchoring) dropMixedPageTracks(ctx context.Context, identity ResolvedArtistIdentity, trackGroups []core.ReleaseGroup, albumGroups albumGroupsFetch) []core.ReleaseGroup {
	if identity.MBID == "" {
		return trackGroups
	}
	albums := albumGroups(ctx, identity)
	titles, err := a.releaseGroupTitles(ctx, identity.MBID)
	if err != nil || len(titles) == 0 {
		return trackGroups
	}
	return core.FilterMixedPageTracks(core.NormalizeTitleSet(titles), albums, trackGroups)
}

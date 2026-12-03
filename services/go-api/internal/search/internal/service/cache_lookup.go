package service

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/music"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

func degraded(err error) error {
	if err == nil || errors.Is(err, domain.ErrEnrichmentDegraded) {
		return err
	}
	return fmt.Errorf("%w: %w", domain.ErrEnrichmentDegraded, err)
}

func CachedLookup[T any](
	ctx context.Context,
	cache ports.NameKeyedCache[T],
	nameKey string,
	empty T,
	fetch func(context.Context) (T, bool, error),
) (T, error) {
	if value, hit := cachedOutcome(ctx, cache, nameKey, empty); hit {
		return value, nil
	}

	value, found, err := fetch(ctx)
	if err != nil {
		return empty, degraded(err)
	}
	remember(ctx, cache, nameKey, value, found)
	if !found {
		return empty, nil
	}
	return value, nil
}

func cachedOutcome[T any](ctx context.Context, cache ports.NameKeyedCache[T], nameKey string, empty T) (T, bool) {
	if nameKey == "" {
		return empty, false
	}
	if cached, found, _ := cache.Get(ctx, nameKey); found {
		return cached, true
	}
	if negative, _ := cache.GetNegative(ctx, nameKey); negative {
		return empty, true
	}
	return empty, false
}

func remember[T any](ctx context.Context, cache ports.NameKeyedCache[T], nameKey string, value T, found bool) {
	switch {
	case nameKey == "":
	case !found:
		if err := cache.SetNegative(ctx, nameKey); err != nil {
			slog.WarnContext(ctx, "enrichment.cache_set_negative_failed", logging.KeyError, err)
		}
	default:
		if err := cache.Set(ctx, nameKey, value); err != nil {
			slog.WarnContext(ctx, "enrichment.cache_set_failed", logging.KeyError, err)
		}
	}
}

func kindNameKey(kind domain.ResultKind, artist, title string) string {
	nameKey := music.MatchKey(artist, title)
	if nameKey == "" {
		return ""
	}
	return kind.String() + music.KeySeparator + nameKey
}

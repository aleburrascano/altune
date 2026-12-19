package shell

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/shared/logging"
	"context"
	"log/slog"
)

type creditResolver struct {
	credits ports.FeaturedArtistCreditSource
}

func NewFeaturedArtistResolver(credits ports.FeaturedArtistCreditSource) ports.FeaturedArtistResolver {
	return creditResolver{credits: credits}
}

func (r creditResolver) Resolve(ctx context.Context, artist, title string) ([]core.FeaturedArtist, error) {
	credits, err := r.credits.FeaturedArtistCredits(ctx, artist, title)
	if err != nil {
		return nil, err
	}
	out := make([]core.FeaturedArtist, 0, len(credits))
	for _, credit := range credits {
		if fa, ok := storableFeaturedArtist(ctx, credit); ok {
			out = append(out, fa)
		}
	}
	return out, nil
}

func storableFeaturedArtist(ctx context.Context, credit ports.FeaturedArtistCredit) (core.FeaturedArtist, bool) {
	fa, ok := core.NewFeaturedArtist(credit.Name, core.MBID(credit.MBID), core.DeezerID(credit.DeezerID))
	if !ok {
		return core.FeaturedArtist{}, false
	}
	if err := core.ValidateFeaturedArtist(fa); err != nil {
		slog.WarnContext(ctx, "featured artist skipped: exceeds field cap",
			"name_length", len(fa.Name), "mbid_length", len(fa.MBID), logging.KeyError, err)
		return core.FeaturedArtist{}, false
	}
	return fa, true
}

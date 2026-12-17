package coverartarchive

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type CoverArtArchiveResolver struct {
	client *http.Client
}

func NewCoverArtArchiveResolver(client *http.Client) *CoverArtArchiveResolver {
	return &CoverArtArchiveResolver{client: client}
}

func (r *CoverArtArchiveResolver) Resolve(ctx context.Context, kind domain.ResultKind, title, subtitle, mbid string) (string, error) {
	if mbid == "" {
		return "", nil
	}
	if kind == domain.ResultKindArtist {
		return "", nil
	}

	u := fmt.Sprintf("https://coverartarchive.org/release-group/%s/front-1200", url.PathEscape(mbid))

	req, err := outbound.NewHeadRequest(ctx, u, outbound.WithHeader("Accept", "image/*"))
	if err != nil {
		return providers.ArtworkFailure(domain.ProviderCoverArtArchive, err)
	}

	resp, err := outbound.Send(r.client, req)
	if err != nil {
		return providers.ArtworkFailure(domain.ProviderCoverArtArchive, err)
	}
	_ = resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotFound, http.StatusBadRequest:
		return "", nil
	case http.StatusTemporaryRedirect, http.StatusFound, http.StatusMovedPermanently:
		if loc := resp.Header.Get("Location"); loc != "" {
			return loc, nil
		}
	case http.StatusOK:
		return u, nil
	}

	return providers.ArtworkFailure(domain.ProviderCoverArtArchive, outbound.StatusError{Status: resp.StatusCode, Host: resp.Request.URL.Host})
}

func (*CoverArtArchiveResolver) ArtworkSource() domain.Provider {
	return domain.ProviderCoverArtArchive
}

type CoverArtArchiveIdentityResolver struct {
	*CoverArtArchiveResolver
}

func NewCoverArtArchiveIdentityResolver(r *CoverArtArchiveResolver) CoverArtArchiveIdentityResolver {
	return CoverArtArchiveIdentityResolver{CoverArtArchiveResolver: r}
}

func (r CoverArtArchiveIdentityResolver) ResolveByIdentity(ctx context.Context, kind domain.ResultKind, id ports.ArtworkIdentity) (string, error) {
	return r.Resolve(ctx, kind, "", "", id.MBID)
}

var _ ports.IdentityArtworkLookup = CoverArtArchiveIdentityResolver{}

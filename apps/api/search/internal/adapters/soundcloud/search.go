package soundcloud

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"context"
	"net/url"
	"strings"
)

const scMaxSearchPages = 5

func scFetchList[T any](
	ctx context.Context,
	a *SoundCloudAPIAdapter,
	urlFn func(clientID string) string,
	mapFn func(T) (domain.SearchResult, bool),
) ([]domain.SearchResult, error) {
	var out []domain.SearchResult
	err := a.resolveAndFetch(ctx, func(clientID string) (int, error) {
		var body struct {
			Collection []T `json:"collection"`
		}
		status, err := a.getJSON(ctx, urlFn(clientID), &body)
		if err != nil {
			return status, err
		}
		out = make([]domain.SearchResult, 0, len(body.Collection))
		for _, item := range body.Collection {
			if r, ok := mapFn(item); ok {
				out = append(out, r)
			}
		}
		return status, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func scArtworkMatches(kind domain.ResultKind, title, subtitle string, r domain.SearchResult) bool {
	if kind == domain.ResultKindArtist {
		return coversTokensOf(r.Title, title)
	}
	if !coversTokensOf(r.Title, title) {
		return false
	}
	return subtitle == "" || coversTokensOf(r.Title+" "+r.Subtitle, subtitle)
}

func coversTokensOf(haystack, needle string) bool {
	want := strings.Fields(music.NormalizeForMatch(needle))
	if len(want) == 0 {
		return false
	}
	have := tokenSet(haystack)
	for _, token := range want {
		if !have[token] {
			return false
		}
	}
	return true
}

func tokenSet(s string) map[string]bool {
	tokens := map[string]bool{}
	for _, token := range strings.Fields(music.NormalizeForMatch(s)) {
		tokens[token] = true
	}
	return tokens
}

func sameHost(base, other *url.URL) bool {
	return other.Scheme == base.Scheme && other.Host == base.Host
}

func appendClientID(href, clientID string) string {
	if href == "" {
		return ""
	}
	sep := "?"
	if strings.Contains(href, "?") {
		sep = "&"
	}
	return href + sep + "client_id=" + url.QueryEscape(clientID)
}

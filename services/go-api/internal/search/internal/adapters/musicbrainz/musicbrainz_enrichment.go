package musicbrainz

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/music"
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

var _ ports.DetailsProvider = (*MusicBrainzAdapter)(nil)

func (a *MusicBrainzAdapter) Lookup(ctx context.Context, kind domain.ResultKind, mbid string) (domain.MusicBrainzEnrichment, error) {
	if mbid == "" {
		return domain.EmptyEnrichment(), nil
	}

	switch kind {
	case domain.ResultKindArtist:
		u := fmt.Sprintf(
			musicbrainzAPIBaseURL+"/artist/%s?inc=genres+ratings+url-rels&fmt=json",
			url.PathEscape(mbid),
		)
		var body mbLookupArtist
		if err := a.getJSON(ctx, u, &body); err != nil {
			return domain.EmptyEnrichment(), err
		}
		e := domain.EmptyEnrichment()
		e.MBID = domain.MusicBrainzID(mbid)
		e.Genres = sortedGenres(body.Genres)
		e.Rating = body.Rating.Value
		e.RatingVotes = body.Rating.VotesCount
		e.ExternalIDs = externalIDsFromRelations(body.Relations)
		return e, nil

	case domain.ResultKindAlbum:
		u := fmt.Sprintf(
			musicbrainzAPIBaseURL+"/release-group/%s?inc=genres+ratings&fmt=json",
			url.PathEscape(mbid),
		)
		var body mbLookupReleaseGroup
		if err := a.getJSON(ctx, u, &body); err != nil {
			return domain.EmptyEnrichment(), err
		}
		e := domain.EmptyEnrichment()
		e.MBID = domain.MusicBrainzID(mbid)
		e.Genres = sortedGenres(body.Genres)
		e.Rating = body.Rating.Value
		e.RatingVotes = body.Rating.VotesCount
		e.Year = parseBirthYear(body.FirstReleaseDate)
		e.PrimaryType = body.PrimaryType
		if len(body.SecondaryTypes) > 0 {
			e.SecondaryTypes = body.SecondaryTypes
		}
		return e, nil

	case domain.ResultKindUnknown, domain.ResultKindTrack, domain.ResultKindPlaylist:
		return domain.EmptyEnrichment(), nil
	}
	return domain.EmptyEnrichment(), nil
}

func (a *MusicBrainzAdapter) ResolveMBID(ctx context.Context, kind domain.ResultKind, title, subtitle string) (string, error) {
	titleNorm := music.NormalizeForMatch(title)
	if titleNorm == "" {
		return "", nil
	}
	subtitleNorm := music.NormalizeForMatch(subtitle)

	switch kind {
	case domain.ResultKindArtist:
		return a.findArtistMBID(ctx, title, titleNorm)
	case domain.ResultKindAlbum:
		return a.findAlbumMBID(ctx, title, titleNorm, subtitleNorm)
	case domain.ResultKindTrack:
		return a.findTrackMBID(ctx, title, titleNorm, subtitleNorm)
	case domain.ResultKindUnknown, domain.ResultKindPlaylist:
		return "", nil
	}
	return "", nil
}

func (a *MusicBrainzAdapter) findArtistMBID(ctx context.Context, title, titleNorm string) (string, error) {
	artists, err := a.fetchArtistMatches(ctx, title)
	if err != nil {
		return "", err
	}
	for _, art := range artists {
		if music.NormalizeForMatch(art.Name) == titleNorm {
			return art.ID, nil
		}
	}
	return "", nil
}

func (a *MusicBrainzAdapter) findAlbumMBID(ctx context.Context, title, titleNorm, subtitleNorm string) (string, error) {
	groups, err := a.fetchReleaseGroupMatches(ctx, title)
	if err != nil {
		return "", err
	}
	for _, rg := range groups {
		if music.NormalizeForMatch(rg.Title) != titleNorm {
			continue
		}
		if subtitleNorm != "" && !creditMatches(rg.ArtistCredit, subtitleNorm) {
			continue
		}
		return rg.ID, nil
	}
	return "", nil
}

func (a *MusicBrainzAdapter) findTrackMBID(ctx context.Context, title, titleNorm, subtitleNorm string) (string, error) {
	recs, err := a.fetchRecordingMatches(ctx, title)
	if err != nil {
		return "", err
	}
	for _, rec := range recs {
		if music.NormalizeForMatch(rec.Title) != titleNorm {
			continue
		}
		if subtitleNorm != "" && !creditMatches(rec.ArtistCredit, subtitleNorm) {
			continue
		}
		return rec.ID, nil
	}
	return "", nil
}

func creditMatches(credit []mbArtistRef, wantNorm string) bool {
	if len(credit) == 0 {
		return false
	}
	return music.NormalizeForMatch(credit[0].Name) == wantNorm
}

func sortedGenres(genres []mbGenre) []string {
	if len(genres) == 0 {
		return []string{}
	}
	type g struct {
		name  string
		count int
	}
	seen := make(map[string]int, len(genres))
	deduped := make([]g, 0, len(genres))
	for _, raw := range genres {
		name := strings.TrimSpace(raw.Name)
		if name == "" {
			continue
		}
		if idx, ok := seen[name]; ok {
			deduped[idx].count = max(deduped[idx].count, raw.Count)
			continue
		}
		seen[name] = len(deduped)
		deduped = append(deduped, g{name: name, count: raw.Count})
	}
	sort.SliceStable(deduped, func(i, j int) bool {
		if deduped[i].count != deduped[j].count {
			return deduped[i].count > deduped[j].count
		}
		return deduped[i].name < deduped[j].name
	})
	out := make([]string, len(deduped))
	for i := range deduped {
		out[i] = deduped[i].name
	}
	return out
}

func externalIDsFromRelations(relations []mbRelation) map[domain.Provider]string {
	ids := map[domain.Provider]string{}
	for _, rel := range relations {
		key, ok := relationKey(rel)
		if !ok {
			continue
		}
		if _, exists := ids[key]; exists {
			continue
		}
		if id := lastPathSegment(rel.URL.Resource); id != "" {
			ids[key] = id
		}
	}
	return ids
}

func relationKey(rel mbRelation) (domain.Provider, bool) {
	res := rel.URL.Resource
	switch rel.Type {
	case domain.ProviderDiscogs.String():
		return domain.ProviderDiscogs, true
	case domain.ProviderWikidata.String():
		return domain.ProviderWikidata, true
	case domain.ProviderSoundCloud.String():
		return domain.ProviderSoundCloud, true
	case "free streaming", "streaming", "purchase for download":
		switch {
		case strings.Contains(res, "open.spotify.com"):
			return domain.ProviderSpotify, true
		case strings.Contains(res, "deezer.com"):
			return domain.ProviderDeezer, true
		case strings.Contains(res, "music.apple.com"):
			return domain.ProviderITunes, true
		}
	}
	return "", false
}

func lastPathSegment(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	p := strings.TrimRight(u.Path, "/")
	if p == "" {
		return ""
	}
	if idx := strings.LastIndex(p, "/"); idx >= 0 {
		return p[idx+1:]
	}
	return p
}

type mbGenre struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type mbRating struct {
	Value      float64 `json:"value"`
	VotesCount int     `json:"votes-count"`
}

type mbRelationURL struct {
	Resource string `json:"resource"`
}

type mbRelation struct {
	Type string        `json:"type"`
	URL  mbRelationURL `json:"url"`
}

type mbLookupArtist struct {
	Genres    []mbGenre    `json:"genres"`
	Rating    mbRating     `json:"rating"`
	Relations []mbRelation `json:"relations"`
}

type mbLookupReleaseGroup struct {
	Genres           []mbGenre `json:"genres"`
	Rating           mbRating  `json:"rating"`
	FirstReleaseDate string    `json:"first-release-date"`
	PrimaryType      string    `json:"primary-type"`
	SecondaryTypes   []string  `json:"secondary-types"`
}

package artist

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"cmp"
	"slices"
	"strings"
)

const AppearsOnShown = 20

type AlbumHit struct {
	ID       album.ID
	URL      string
	Title    string
	Artists  []string
	Release  core.RecordType
	Year     int
	Image    string
	Explicit bool
}

type AppearanceOutcome int

const (
	AppearancePending AppearanceOutcome = iota + 1
	AppearanceLinked
	AppearanceNone
	AppearanceAmbiguous
	AppearanceFailed
)

type AppearanceLink struct {
	outcome AppearanceOutcome
	album   AlbumHit
}

func NewAppearanceLink(outcome AppearanceOutcome, hit AlbumHit) (AppearanceLink, error) {
	hasAlbum := hit.ID != album.ID{}
	switch outcome {
	case AppearanceLinked:
		if !hasAlbum {
			return AppearanceLink{}, ErrLinkedWithoutAlbum
		}
		return AppearanceLink{outcome: outcome, album: hit}, nil
	case AppearancePending, AppearanceNone, AppearanceAmbiguous, AppearanceFailed:
		if hasAlbum {
			return AppearanceLink{}, ErrAlbumWithoutLink
		}
		return AppearanceLink{outcome: outcome}, nil
	}
	return AppearanceLink{}, ErrUnknownAppearance
}

func (l AppearanceLink) Outcome() AppearanceOutcome { return l.outcome }

func (l AppearanceLink) Album() AlbumHit { return l.album }

func DecideAppearance(candidate store.AppearanceCandidate, hits []AlbumHit) AppearanceLink {
	var matched []AlbumHit
	for _, hit := range hits {
		if !matches(candidate, hit) || slices.ContainsFunc(matched, func(m AlbumHit) bool { return m.ID == hit.ID }) {
			continue
		}
		matched = append(matched, hit)
	}
	switch len(matched) {
	case 0:
		return AppearanceLink{outcome: AppearanceNone}
	case 1:
		return AppearanceLink{outcome: AppearanceLinked, album: matched[0]}
	}
	return AppearanceLink{outcome: AppearanceAmbiguous}
}

func matches(candidate store.AppearanceCandidate, hit AlbumHit) bool {
	return hit.ID != album.ID{} && len(hit.Artists) > 0 && find.SameTitle(candidate.Title, hit.Title) &&
		(find.SameArtist(candidate.Lead, hit.Artists[0]) || find.SameArtist(candidate.Lead, creditLine(hit.Artists))) &&
		find.SameReleaseType(candidate.Release, hit.Release)
}

func creditLine(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " & " + names[len(names)-1]
}

func QueryOf(candidate store.AppearanceCandidate) string {
	return candidate.Title + " " + candidate.Lead
}

type Appearances struct {
	Checked    store.Fetched
	Linked     []AlbumHit
	Candidates []store.StoredAppearance
}

func appearsOn(page Page, linked []AlbumHit) []find.Result {
	own := map[core.ProviderExternalID]bool{}
	for _, item := range slices.Concat(page.Albums.Items, page.Singles.Items) {
		own[item.Source.ExternalID] = true
	}
	var shown []AlbumHit
	for _, hit := range linked {
		id := hit.ID.ExternalID()
		if own[id] {
			continue
		}
		own[id] = true
		shown = append(shown, hit)
	}
	slices.SortStableFunc(shown, func(a, b AlbumHit) int { return cmp.Compare(b.Year, a.Year) })
	shown = shown[:min(len(shown), AppearsOnShown)]
	out := make([]find.Result, len(shown))
	for i, hit := range shown {
		out[i] = find.Result{
			Kind: find.KindAlbum, Title: hit.Title, Artists: slices.Clone(hit.Artists), Year: hit.Year, Release: hit.Release,
			Explicit: hit.Explicit, Image: hit.Image,
			Sources: []core.ProviderLink{{Provider: core.ProviderYouTube, ExternalID: hit.ID.ExternalID(), URL: hit.URL}},
		}
	}
	return out
}

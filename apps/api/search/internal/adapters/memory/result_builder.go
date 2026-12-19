package memory

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
)

type ResultOption func(*core.SearchResult)

func NewResult(kind core.ResultKind, title string, opts ...ResultOption) core.SearchResult {
	r := core.SearchResult{Kind: kind, Title: title}
	for _, opt := range opts {
		opt(&r)
	}
	return r
}

func WithSubtitle(subtitle string) ResultOption {
	return func(r *core.SearchResult) { r.Subtitle = subtitle }
}

func WithImageURL(url string) ResultOption {
	return func(r *core.SearchResult) { r.ImageURL = url }
}

func WithArtworkSource(source core.Provider) ResultOption {
	return func(r *core.SearchResult) { r.ArtworkSource = source }
}

func WithConfidence(c core.Confidence) ResultOption {
	return func(r *core.SearchResult) { r.Confidence = c }
}

func WithSources(sources []core.ProviderLink) ResultOption {
	return func(r *core.SearchResult) { r.Sources = sources }
}

func WithSource(provider core.Provider, id, url string) ResultOption {
	return func(r *core.SearchResult) {
		r.Sources = append(r.Sources, core.ProviderLink{Provider: provider, ExternalID: core.ProviderExternalID(id), URL: url})
	}
}

func WithAlsoOn(provider core.Provider) ResultOption {
	return WithSource(provider, "x", "https://x")
}

func WithTopPick() ResultOption {
	return func(r *core.SearchResult) { r.Extras.TopPick = true }
}

func WithPopularity(p float64) ResultOption {
	return func(r *core.SearchResult) { r.Popularity = p }
}

func WithProviderRank(rank int64) ResultOption {
	return func(r *core.SearchResult) { r.ProviderRank = rank }
}

func WithISRCCode(isrc string) ResultOption {
	return func(r *core.SearchResult) { r.ISRC = isrc }
}

func WithRecordingMBID(mbid string) ResultOption {
	return func(r *core.SearchResult) { r.RecordingMBID = core.MusicBrainzID(mbid) }
}

func WithReleaseMBID(mbid string) ResultOption {
	return func(r *core.SearchResult) { r.ReleaseMBID = core.MusicBrainzID(mbid) }
}

func WithReleaseGroupMBID(mbid string) ResultOption {
	return func(r *core.SearchResult) { r.ReleaseGroupMBID = core.MusicBrainzID(mbid) }
}

func WithArtistMBID(mbid string) ResultOption {
	return func(r *core.SearchResult) { r.ArtistMBID = core.MusicBrainzID(mbid) }
}

func WithUPC(upc string) ResultOption {
	return func(r *core.SearchResult) { r.UPC = upc }
}

func WithXref(xref map[core.Provider]string) ResultOption {
	return func(r *core.SearchResult) { r.Xref = xref }
}

func WithYear(year int) ResultOption {
	return func(r *core.SearchResult) { r.Year = year }
}

func WithReleaseDate(date string) ResultOption {
	return func(r *core.SearchResult) { r.ReleaseDate = date }
}

func WithTrackCount(n int) ResultOption {
	return func(r *core.SearchResult) { r.TrackCount = n }
}

func WithFanCount(n int64) ResultOption {
	return func(r *core.SearchResult) { r.FanCount = n }
}

func WithAlbum(album string) ResultOption {
	return func(r *core.SearchResult) { r.Album = album }
}

func WithDuration(seconds int) ResultOption {
	return func(r *core.SearchResult) { r.Duration = music.KnownTrackLength(float64(seconds)) }
}

func WithSignature(signature string) ResultOption {
	return func(r *core.SearchResult) { r.Signature = signature }
}

func WithRecordType(t core.RecordType) ResultOption {
	return func(r *core.SearchResult) { r.RecordType = t }
}

func WithTrackPosition(p core.TrackPosition) ResultOption {
	return func(r *core.SearchResult) { r.TrackPosition = p }
}

func WithExplicit(explicit *bool) ResultOption {
	return func(r *core.SearchResult) { r.Explicit = explicit }
}

func WithArtworkPath(p core.ArtworkPath) ResultOption {
	return func(r *core.SearchResult) { r.ArtworkPath = p }
}

func WithResolutionTier(t core.ResolutionTierStamp) ResultOption {
	return func(r *core.SearchResult) { r.ResolutionTier = t }
}

func WithExtras(extras core.Extras) ResultOption {
	return func(r *core.SearchResult) { r.Extras = extras }
}

func AlbumTitles(items []core.SearchResult) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Title)
	}
	return out
}

func TrackFrom(provider core.Provider, id, title, artist string) core.SearchResult {
	return core.SearchResult{
		Kind:     core.ResultKindTrack,
		Title:    title,
		Subtitle: artist,
		Sources:  []core.ProviderLink{{Provider: provider, ExternalID: core.ProviderExternalID(id)}},
	}
}

func AlbumFrom(provider core.Provider, id, title string, opts ...ResultOption) core.SearchResult {
	return With(core.SearchResult{
		Kind:     core.ResultKindAlbum,
		Title:    title,
		Subtitle: "Che",
		Sources:  []core.ProviderLink{{Provider: provider, ExternalID: core.ProviderExternalID(id)}},
	}, opts...)
}

func AlbumSearchResult(artist, deezerID string) core.SearchResult {
	return core.SearchResult{
		Kind: core.ResultKindAlbum, Title: "Empty Clip", Subtitle: artist,
		Sources: []core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: core.ProviderExternalID(deezerID)}},
	}
}

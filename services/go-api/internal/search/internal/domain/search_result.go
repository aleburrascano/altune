package domain

import (
	"altune/go-api/internal/shared/music"
	"net/url"
)

type ProviderLink struct {
	Provider   ProviderName
	ExternalID ProviderExternalID
	URL        string
}

type SearchResult struct {
	Kind             ResultKind
	Title            string
	Subtitle         string
	ImageURL         string
	ArtworkSource    ProviderKey
	Confidence       Confidence
	Sources          []ProviderLink
	Popularity       float64
	ISRC             string
	RecordingMBID    MusicBrainzID
	ReleaseMBID      MusicBrainzID
	ReleaseGroupMBID MusicBrainzID
	ArtistMBID       MusicBrainzID
	UPC              string
	Xref             map[ProviderKey]string
	Year             int
	ReleaseDate      string
	TrackCount       int
	ProviderRank     int64
	FanCount         int64
	Album            string
	Duration         music.TrackLength
	DeezerAlbumID    DeezerAlbumID
	Signature        string
	RecordType       RecordType
	TrackPosition    TrackPosition
	Contributors     []Contributor
	Explicit         *bool
	ArtworkPath      ArtworkPath
	ResolutionTier   ResolutionTierStamp
	Extras           Extras
}

func (r SearchResult) IdentityMBID() MusicBrainzID {
	switch r.Kind {
	case ResultKindTrack:
		return r.RecordingMBID
	case ResultKindAlbum:
		return r.ReleaseGroupMBID
	case ResultKindArtist:
		return r.ArtistMBID
	case ResultKindUnknown, ResultKindPlaylist:
		return ""
	}
	return ""
}

func (r SearchResult) EntityMBID() MusicBrainzID {
	if id := r.IdentityMBID(); id != "" {
		return id
	}
	if r.Kind == ResultKindAlbum {
		return r.ReleaseMBID
	}
	return ""
}

func (r SearchResult) HasEntityMBID() bool {
	return r.RecordingMBID != "" || r.ReleaseMBID != "" || r.ReleaseGroupMBID != "" || r.ArtistMBID != ""
}

type CollapsedArtistSummary struct {
	Title    string
	Subtitle string
	ImageURL string
	Sources  []ProviderLink
	Extras   Extras
}

func NewProviderResult(kind ResultKind, title, subtitle, imageURL string, source ProviderLink, extras Extras) SearchResult {
	return SearchResult{
		Kind:       kind,
		Title:      title,
		Subtitle:   subtitle,
		ImageURL:   SafeImageURL(imageURL),
		Confidence: ConfidenceLow,
		Sources:    []ProviderLink{source},
		Extras:     extras,
	}
}

func ResultSignature(r SearchResult) string {
	return r.Kind.String() + "|" +
		music.NormalizeForMatch(r.Title) + "|" +
		music.NormalizeForMatch(r.Subtitle)
}

func SignatureOf(r SearchResult) string {
	if r.Signature != "" {
		return r.Signature
	}
	return ResultSignature(r)
}

func SafeImageURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return ""
	}
	return raw
}

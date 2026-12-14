package domain

import (
	"altune/api/shared/music"
	"net/url"
	"slices"
	"strings"
)

type ProviderLink struct {
	Provider   Provider
	ExternalID ProviderExternalID
	URL        string
}

type SearchResult struct {
	Kind             ResultKind
	Title            string
	Subtitle         string
	ImageURL         string
	ArtworkSource    Provider
	Confidence       Confidence
	Sources          []ProviderLink
	Popularity       float64
	ISRC             string
	RecordingMBID    MusicBrainzID
	ReleaseMBID      MusicBrainzID
	ReleaseGroupMBID MusicBrainzID
	ArtistMBID       MusicBrainzID
	UPC              string
	OtherISRCs       []string
	OtherUPCs        []string
	Xref             map[Provider]string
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

func (r SearchResult) ISRCSet() []string {
	return identifierSet(r.ISRC, r.OtherISRCs, music.CanonicalISRC)
}

func (r SearchResult) UPCSet() []string {
	return identifierSet(r.UPC, r.OtherUPCs, strings.TrimSpace)
}

func identifierSet(primary string, others []string, canonical func(string) string) []string {
	var set []string
	for _, v := range append([]string{primary}, others...) {
		if c := canonical(v); c != "" && !slices.Contains(set, c) {
			set = append(set, c)
		}
	}
	return set
}

func (r *SearchResult) CarryCodes(from ...SearchResult) {
	var isrcs, upcs []string
	for _, f := range from {
		isrcs = append(isrcs, f.ISRCSet()...)
		upcs = append(upcs, f.UPCSet()...)
	}
	r.OtherISRCs = remainder(music.CanonicalISRC(r.ISRC), isrcs)
	r.OtherUPCs = remainder(strings.TrimSpace(r.UPC), upcs)
}

func remainder(primary string, all []string) []string {
	var out []string
	for _, v := range all {
		if v != primary && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func (r SearchResult) ArtworkConfidenceRank() int {
	if r.ImageURL == "" {
		return ArtworkRankNone
	}
	switch r.ArtworkPath {
	case ArtworkPathDurableIdentity, ArtworkPathIdentity:
		return ArtworkRankIdentity
	case ArtworkPathName:
		return ArtworkRankProvider
	case ArtworkPathNone, ArtworkPathProvider, ArtworkPathCache, ArtworkPathDegraded, ArtworkPathPending:
	}
	if r.HasArtworkIdentity() {
		return ArtworkRankIdentity
	}
	return ArtworkRankProvider
}

func (r SearchResult) HasArtworkIdentity() bool {
	return r.EntityMBID() != "" || r.ISRC != "" || r.UPC != "" || len(r.Xref) > 0
}

func (r SearchResult) RecordingIdentity() music.RecordingIdentity {
	return music.RecordingIdentity{
		Title:            r.Title,
		Artist:           r.Subtitle,
		Album:            r.Album,
		Year:             r.Year,
		ReleaseDate:      r.ReleaseDate,
		RecordType:       string(r.RecordType),
		ISRC:             r.ISRC,
		RecordingMBID:    string(r.RecordingMBID),
		ReleaseMBID:      string(r.ReleaseMBID),
		ReleaseGroupMBID: string(r.ReleaseGroupMBID),
		ArtistMBID:       string(r.ArtistMBID),
		UPC:              r.UPC,
		DeezerAlbumID:    string(r.DeezerAlbumID),
		Position:         music.TrackPosition{Disc: r.TrackPosition.Disc, Track: r.TrackPosition.Track},
		TrackCount:       r.TrackCount,
		Contributors:     contributorsOf(r.Contributors),
		Explicit:         explicitOf(r.Explicit),
		DurationSeconds:  r.Duration.Seconds(),
		Sources:          sourcesOf(r.Sources),
		Xref:             xrefOf(r.Xref),
	}
}

func contributorsOf(found []Contributor) []music.Contributor {
	if len(found) == 0 {
		return nil
	}
	out := make([]music.Contributor, len(found))
	for i, c := range found {
		out[i] = music.Contributor{ProviderID: string(c.ProviderID), Name: c.Name, Role: string(c.Role)}
	}
	return out
}

func explicitOf(flag *bool) *bool {
	if flag == nil {
		return nil
	}
	copied := *flag
	return &copied
}

func sourcesOf(links []ProviderLink) []music.ProviderRef {
	if len(links) == 0 {
		return nil
	}
	out := make([]music.ProviderRef, len(links))
	for i, l := range links {
		out[i] = music.ProviderRef{Provider: l.Provider.String(), ExternalID: string(l.ExternalID), URL: l.URL}
	}
	return out
}

func xrefOf(xref map[Provider]string) map[string]string {
	if len(xref) == 0 {
		return nil
	}
	out := make(map[string]string, len(xref))
	for k, v := range xref {
		out[string(k)] = v
	}
	return out
}

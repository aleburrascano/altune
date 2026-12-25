package handler

import (
	"altune/api/search/internal/core"
	"altune/api/shared/httpserver"
	"altune/api/shared/music"
	"encoding/json"
	"fmt"

	"github.com/swaggest/jsonschema-go"
)

type searchQuery struct {
	Q           string        `query:"q" required:"true" maxLength:"200" maxWords:"32"`
	Limit       int           `query:"limit" default:"20" minimum:"0" maximum:"50" description:"0 selects the default page size."`
	Offset      int           `query:"offset" default:"0" minimum:"0" maximum:"200"`
	Kinds       string        `query:"kinds"`
	SaveHistory string        `query:"save_history"`
	SearchID    core.SearchID `query:"search_id"`
}

type suggestQuery struct {
	Q     string `query:"q" required:"true"`
	Limit int    `query:"limit" default:"5" minimum:"0" maximum:"10" description:"0 selects the default page size."`
}

type searchHistoryQuery struct {
	Limit int `query:"limit" default:"10" minimum:"0" maximum:"100" description:"0 selects the default page size."`
}

type relatedTracksQuery struct {
	Limit int `query:"limit" default:"20" minimum:"0" maximum:"50" description:"0 selects the default page size."`
}

type textQuery struct {
	Q string `query:"q"`
}

type providerRefs string

type albumTracksQuery struct {
	Limit  int                `query:"limit" default:"250" minimum:"0" maximum:"250" description:"0 selects the default page size."`
	Title  string             `query:"title"`
	Artist string             `query:"artist"`
	MBID   core.MusicBrainzID `query:"mbid"`
	IDs    providerRefs       `query:"ids"`
}

type artistContentQuery struct {
	IDs         providerRefs `query:"ids"`
	TracksLimit int          `query:"tracks_limit" default:"5" minimum:"0" maximum:"50" description:"0 selects the default page size."`
	AlbumsLimit int          `query:"albums_limit" default:"100" minimum:"0" maximum:"200" description:"0 selects the default page size."`
}

type artistUnreleasedQuery struct {
	Name string       `query:"name"`
	IDs  providerRefs `query:"ids"`
	Q    string       `query:"q" maxLength:"200" description:"Keeps only the songs whose title contains this text, ignoring case, accents and punctuation. Empty means no filter."`
}

type enrichmentQuery struct {
	Kind     string             `query:"kind" required:"true"`
	Title    string             `query:"title"`
	Subtitle string             `query:"subtitle"`
	MBID     core.MusicBrainzID `query:"mbid"`
}

type namedEnrichmentQuery struct {
	Kind     string `query:"kind" required:"true"`
	Title    string `query:"title" required:"true"`
	Subtitle string `query:"subtitle"`
}

type SearchResultDTO struct {
	Kind            ResultKindName `json:"kind"`
	Title           string         `json:"title"`
	Subtitle        string         `json:"subtitle,omitempty"`
	ImageURL        string         `json:"image_url,omitempty"`
	ArtworkSource   core.Provider  `json:"artwork_source,omitempty"`
	Confidence      ConfidenceName `json:"confidence"`
	ResultSignature string         `json:"result_signature"`
	FavoriteKey     string         `json:"favorite_key"`
	IdentityKey     string         `json:"identity_key,omitempty"`
	Sources         []SourceRefDTO `json:"sources"`
	Extras          ExtrasDTO      `json:"extras"`

	extras   core.Extras
	isrc     string
	position core.TrackPosition
}

type SearchFeaturedArtistDTO struct {
	DeezerID core.DeezerArtistID `json:"deezer_id,omitempty"`
	MBID     core.MusicBrainzID  `json:"mbid,omitempty"`
	Name     string              `json:"name"`
	Role     FeaturedRoleName    `json:"role"`
}

type CollapsedArtistDTO struct {
	Title    string         `json:"title"`
	Subtitle string         `json:"subtitle"`
	ImageURL string         `json:"image_url,omitempty"`
	Sources  []ProviderLink `json:"sources"`
	Extras   ExtrasDTO      `json:"extras"`
}

type ProviderLink struct {
	Provider   core.Provider           `json:"provider"`
	ExternalID core.ProviderExternalID `json:"external_id"`
	URL        string                  `json:"url"`
}

func (l ProviderLink) MarshalJSON() ([]byte, error) {
	body, err := json.Marshal(struct {
		Provider       core.Provider           `json:"provider"`
		ExternalID     core.ProviderExternalID `json:"external_id"`
		URL            string                  `json:"url"`
		LegacyProvider core.Provider           `json:"Provider"`
		LegacyExternal core.ProviderExternalID `json:"ExternalID"`
		LegacyURL      string                  `json:"URL"`
	}{l.Provider, l.ExternalID, l.URL, l.Provider, l.ExternalID, l.URL})
	if err != nil {
		return nil, fmt.Errorf("encode a provider link: %w", err)
	}
	return body, nil
}

func (ProviderLink) JSONSchema() (jsonschema.Schema, error) {
	provider := "#/components/schemas/Provider"
	var providerSchema, externalID, url jsonschema.Schema
	providerSchema.Ref = &provider
	externalID.AddType(jsonschema.String)
	url.AddType(jsonschema.String)
	var s jsonschema.Schema
	s.AddType(jsonschema.Object)
	s.Properties = map[string]jsonschema.SchemaOrBool{
		"provider":    providerSchema.ToSchemaOrBool(),
		"external_id": externalID.ToSchemaOrBool(),
		"url":         url.ToSchemaOrBool(),
	}
	s.Required = []string{"provider", "external_id", "url"}
	return s, nil
}

type ExtrasDTO struct {
	Album                  string                      `json:"album,omitempty"`
	AppleDigitalMaster     bool                        `json:"apple_digital_master,omitempty"`
	Area                   string                      `json:"area,omitempty"`
	ArtistType             string                      `json:"artist_type,omitempty" format:"text"`
	ArtworkPath            core.ArtworkPath            `json:"artwork_path,omitempty"`
	Bio                    string                      `json:"bio,omitempty"`
	CollapsedArtists       []CollapsedArtistDTO        `json:"collapsed_artists,omitempty"`
	Composer               string                      `json:"composer,omitempty"`
	Copyright              string                      `json:"copyright,omitempty"`
	Disambiguation         string                      `json:"disambiguation,omitempty"`
	DiscNumber             int                         `json:"disc_number,omitempty"`
	Duration               int                         `json:"duration,omitempty"`
	Explicit               *bool                       `json:"explicit,omitempty"`
	FeaturedArtists        []SearchFeaturedArtistDTO   `json:"featured_artists,omitempty"`
	Genre                  string                      `json:"genre,omitempty"`
	GenreID                core.DeezerGenreID          `json:"genre_id,omitempty"`
	HasLyrics              bool                        `json:"has_lyrics,omitempty"`
	ISRC                   string                      `json:"isrc,omitempty"`
	LikesCount             int64                       `json:"likes_count,omitempty"`
	MBTags                 string                      `json:"mb_tags,omitempty"`
	MBID                   core.MusicBrainzID          `json:"mbid,omitempty"`
	FanCount               int64                       `json:"nb_fan,omitempty"`
	OwnedAcquisitionStatus music.AcquisitionStatusName `json:"owned_acquisition_status,omitempty"`
	OwnedCount             int                         `json:"owned_count,omitempty"`
	OwnedTrackID           core.OwnedTrackID           `json:"owned_track_id,omitempty"`
	PlaybackCount          int64                       `json:"playback_count,omitempty"`
	PreviewURL             string                      `json:"preview_url,omitempty"`
	Rank                   int64                       `json:"rank,omitempty"`
	RecordLabel            string                      `json:"record_label,omitempty"`
	RecordType             core.RecordType             `json:"record_type,omitempty"`
	ReleaseDate            string                      `json:"release_date,omitempty"`
	RepostsCount           int64                       `json:"reposts_count,omitempty"`
	ResolutionTier         ResolutionTierName          `json:"resolution_tier,omitempty"`
	SecondaryTypes         string                      `json:"secondary_types,omitempty"`
	Source                 ExtrasSourceName            `json:"source,omitempty"`
	TopPick                bool                        `json:"top_pick,omitempty"`
	TrackCount             int                         `json:"track_count,omitempty"`
	TrackNumber            int                         `json:"track_number,omitempty"`
	UPC                    string                      `json:"upc,omitempty"`
	Year                   int                         `json:"year,omitempty"`
}

func extrasToDTO(e core.Extras) ExtrasDTO {
	dto := mirror[ExtrasDTO](e)
	retireExtras(&dto)
	return dto
}

func retireExtras(dto *ExtrasDTO) {
	dto.AppleDigitalMaster = false
	dto.ArtworkPath = ""
	dto.GenreID = 0
	dto.LikesCount = 0
	dto.PlaybackCount = 0
	dto.RepostsCount = 0
	dto.ResolutionTier = ""
	dto.TopPick = false
	dto.UPC = ""
	for i := range dto.CollapsedArtists {
		retireExtras(&dto.CollapsedArtists[i].Extras)
	}
}

type SourceRefDTO struct {
	Provider   core.Provider           `json:"provider"`
	ExternalID core.ProviderExternalID `json:"external_id"`
	URL        string                  `json:"url"`
}

type ProviderStatusDTO struct {
	Provider    core.Provider      `json:"provider"`
	Status      ProviderStatusName `json:"status"`
	LatencyMs   int64              `json:"latency_ms"`
	ResultCount int                `json:"result_count"`
}

type RelatedGroupDTO struct {
	Relationship core.RelationshipKind `json:"relationship"`
	RelatedTo    string                `json:"related_to"`
	Items        []SearchResultDTO     `json:"items"`
}

type ResultSectionDTO struct {
	Kind    ResultKindName    `json:"kind"`
	Items   []SearchResultDTO `json:"items"`
	HasMore bool              `json:"has_more"`
}

type DiscoverySearchResponse struct {
	Query          string              `json:"query"`
	QueryNorm      string              `json:"query_norm"`
	SearchID       core.SearchID       `json:"search_id"`
	Results        []SearchResultDTO   `json:"results"`
	TopResult      *SearchResultDTO    `json:"top_result,omitempty"`
	Sections       []ResultSectionDTO  `json:"sections"`
	Providers      []ProviderStatusDTO `json:"providers"`
	Partial        bool                `json:"partial"`
	Exploration    bool                `json:"exploration,omitempty"`
	Cache          CacheDTO            `json:"cache"`
	CorrectedQuery string              `json:"corrected_query,omitempty"`
	OriginalQuery  string              `json:"original_query,omitempty"`
	Related        []RelatedGroupDTO   `json:"related,omitempty"`
	Total          int                 `json:"total"`
	Offset         int                 `json:"offset"`
	HasMore        bool                `json:"has_more"`
}

type CacheDTO struct {
	Hit       bool    `json:"hit"`
	FetchedAt *string `json:"fetched_at"`
}

type SearchHistoryItemDTO struct {
	Query      string `json:"query"`
	QueryNorm  string `json:"query_norm"`
	ExecutedAt string `json:"executed_at"`
}

type EventPayloadDTO core.EventPayload

type payloadKind struct {
	Type string `json:"type"`
}

type payloadSchema struct {
	Type                 []string               `json:"type"`
	AdditionalProperties bool                   `json:"additionalProperties"`
	Properties           map[string]payloadKind `json:"properties"`
}

func (EventPayloadDTO) JSONSchemaBytes() ([]byte, error) {
	raw, err := json.Marshal(payloadSchema{
		Type:                 []string{"object", "null"},
		AdditionalProperties: true,
		Properties: map[string]payloadKind{
			core.PayloadKeySessionId:       {Type: "string"},
			core.PayloadKeyResultSignature: {Type: "string"},
			core.PayloadKeyDwellMs:         {Type: "number"},
			core.PayloadKeyTailNoiseTop5:   {Type: "number"},
			core.PayloadKeyZeroResult:      {Type: "boolean"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("encode the event payload schema: %w", err)
	}
	return raw, nil
}

type EventTypeName string

func (EventTypeName) JSONSchema() (jsonschema.Schema, error) {
	var s jsonschema.Schema
	s.AddType(jsonschema.String)
	for _, name := range core.ClientSubmittableTypeNames() {
		s.Enum = append(s.Enum, name)
	}
	for _, name := range core.LegacyTypeNames() {
		s.Enum = append(s.Enum, name)
	}
	return s, nil
}

type discoveryEventCorrelationID string

type DiscoveryEventRequest struct {
	Type             EventTypeName               `json:"type"`
	SearchID         core.SearchID               `json:"search_id"`
	EventID          core.EventID                `json:"event_id"`
	CorrelationID    discoveryEventCorrelationID `json:"correlation_id"`
	ClientOccurredAt string                      `json:"client_occurred_at"`
	Payload          EventPayloadDTO             `json:"payload"`
	IgnoredQueryNorm string                      `json:"query_norm"`
}

type SuggestionDTO struct {
	Text       string                 `json:"text"`
	Kind       core.SpellingHintsKind `json:"kind"`
	Popularity int64                  `json:"popularity"`
}

type SuggestResponse struct {
	Suggestions []SuggestionDTO `json:"suggestions"`
}

func searchResultToDTO(sr core.SearchResult) SearchResultDTO {
	sources := make([]SourceRefDTO, len(sr.Sources))
	for i, s := range sr.Sources {
		sources[i] = SourceRefDTO{
			Provider:   s.Provider,
			ExternalID: s.ExternalID,
			URL:        s.URL,
		}
	}
	extras := sr.Extras.WithWire(sr)
	return SearchResultDTO{
		IdentityKey:     identityKeyOf(sr),
		Kind:            resultKindToWire(sr.Kind),
		Title:           sr.Title,
		Subtitle:        sr.Subtitle,
		ImageURL:        sr.ImageURL,
		Confidence:      confidenceToWire(sr.Confidence),
		ResultSignature: core.SignatureOf(sr),
		FavoriteKey:     core.FavoriteKeyOf(sr),
		Sources:         sources,
		Extras:          extrasToDTO(extras),
		extras:          extras,
		isrc:            sr.ISRC,
		position:        sr.TrackPosition,
	}
}

func identityKeyOf(sr core.SearchResult) string {
	switch sr.Kind {
	case core.ResultKindTrack:
		return music.TrackIdentityKey(sr.Title, sr.Subtitle)
	case core.ResultKindAlbum:
		return music.AlbumIdentityKey(sr.Title, sr.Subtitle)
	case core.ResultKindArtist:
		return music.ArtistIdentityKey(sr.Title)
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return ""
	}
	return ""
}

func searchResultsToDTOs(results []core.SearchResult) []SearchResultDTO {
	dtos := make([]SearchResultDTO, len(results))
	for i, sr := range results {
		dtos[i] = searchResultToDTO(sr)
	}
	return dtos
}

func relatedGroupsToDTOs(groups []core.RelatedGroup) []RelatedGroupDTO {
	if len(groups) == 0 {
		return nil
	}
	dtos := make([]RelatedGroupDTO, 0, len(groups))
	for _, g := range groups {
		dtos = append(dtos, RelatedGroupDTO{
			Relationship: g.Relationship,
			RelatedTo:    g.RelatedTo,
			Items:        searchResultsToDTOs(g.Items),
		})
	}
	return dtos
}

func providerStatusesToDTOs(statuses []core.ProviderSearchResponse) []ProviderStatusDTO {
	dtos := make([]ProviderStatusDTO, len(statuses))
	for i, ps := range statuses {
		dtos[i] = ProviderStatusDTO{
			Provider:    ps.Provider,
			Status:      providerStatusToWire(ps.Status),
			LatencyMs:   ps.LatencyMs,
			ResultCount: ps.ResultCount,
		}
	}
	return dtos
}

type ContentFetchResponseDTO struct {
	Provider core.Provider      `json:"provider_name"`
	Status   ProviderStatusName `json:"status"`
	Items    []SearchResultDTO  `json:"items"`
	Partial  bool               `json:"partial"`
	Code     ContentFetchCode   `json:"code,omitempty"`
}

type ArtistContentResponseDTO struct {
	TopTracks ContentFetchResponseDTO `json:"top_tracks"`
	Albums    ContentFetchResponseDTO `json:"albums"`
}

type EnrichmentResponseDTO struct {
	MBID           core.MusicBrainzID       `json:"mbid"`
	Genres         []string                 `json:"genres"`
	Year           int                      `json:"year"`
	Rating         float64                  `json:"rating"`
	RatingVotes    int                      `json:"rating_votes"`
	PrimaryType    string                   `json:"primary_type" format:"text"`
	SecondaryTypes []string                 `json:"secondary_types"`
	ExternalIDs    map[core.Provider]string `json:"external_ids"`
	ArtworkURL     string                   `json:"artwork_url"`
	HasContent     bool                     `json:"has_content"`
	Degraded       bool                     `json:"degraded"`
}

type DeezerEnrichmentResponseDTO struct {
	BPM             int                       `json:"bpm"`
	Gain            float64                   `json:"gain"`
	Explicit        bool                      `json:"explicit"`
	Label           string                    `json:"label"`
	Genres          []string                  `json:"genres"`
	UPC             string                    `json:"upc"`
	RecordType      core.RecordType           `json:"record_type"`
	FeaturedArtists []SearchFeaturedArtistDTO `json:"featured_artists,omitempty"`
	HasContent      bool                      `json:"has_content"`
	Degraded        bool                      `json:"degraded"`
}

type LyricsResponseDTO struct {
	Plain       string          `json:"plain"`
	SyncedLines []SyncedLineDTO `json:"synced_lines"`
	Writers     []string        `json:"writers"`
	Copyright   string          `json:"copyright"`
	Degraded    bool            `json:"degraded"`
}

type SyncedLineDTO struct {
	Timecode     string `json:"timecode"`
	Line         string `json:"line"`
	Milliseconds int64  `json:"milliseconds"`
	Duration     int64  `json:"duration"`
}

type authFailureRequest struct {
	Reason     *string `json:"reason"`
	AppVersion *string `json:"app_version"`
}

type UnreleasedArtistDTO struct {
	Provider   core.Provider           `json:"provider"`
	ExternalID core.ProviderExternalID `json:"external_id"`
	Name       string                  `json:"name"`
}

type UnreleasedSearchResponseDTO struct {
	Items []UnreleasedSearchItemDTO `json:"items"`
}

type UnreleasedSearchItemDTO struct {
	UnreleasedItemDTO
	Artist UnreleasedArtistDTO `json:"artist"`
}

type UnreleasedItemDTO struct {
	GeniusID         *core.GeniusID         `json:"genius_id"`
	Title            string                 `json:"title"`
	CoverURL         *string                `json:"cover_url"`
	GeniusURL        *string                `json:"genius_url"`
	ReleaseDate      *string                `json:"release_date"`
	HasMedia         *bool                  `json:"has_media"`
	Quality          *string                `json:"quality" format:"text"`
	QualityRank      int                    `json:"quality_rank"`
	TrackerKey       *string                `json:"tracker_key"`
	OffStreaming     bool                   `json:"off_streaming"`
	OpenURL          *string                `json:"open_url,omitempty"`
	OpenHost         *string                `json:"open_host,omitempty"`
	Versions         []UnreleasedVersionDTO `json:"versions,omitempty"`
	AudioLinks       []AudioLinkDTO         `json:"audio_links"`
	Extras           ExtrasDTO              `json:"extras"`
	BestVersionTitle string                 `json:"best_version_title"`
	IdentityKey      string                 `json:"identity_key"`

	extras core.Extras
}

type AudioLinkDTO struct {
	Provider   core.Provider           `json:"provider"`
	ExternalID core.ProviderExternalID `json:"external_id"`
	URL        string                  `json:"url"`
}

type UnreleasedVersionDTO struct {
	Title      string         `json:"title"`
	Label      string         `json:"label,omitempty"`
	Quality    string         `json:"quality,omitempty" format:"text"`
	AudioLinks []AudioLinkDTO `json:"audio_links,omitempty"`
	OpenURL    string         `json:"open_url,omitempty"`
	OpenHost   string         `json:"open_host,omitempty"`
	Extras     ExtrasDTO      `json:"extras"`

	extras core.Extras
}

type UnreleasedResponseDTO struct {
	Items   []UnreleasedItemDTO `json:"items"`
	Pending bool                `json:"pending"`
}

type FavoriteDTO struct {
	Kind     ResultKindName `json:"kind"`
	Key      string         `json:"key"`
	Title    string         `json:"title"`
	Subtitle string         `json:"subtitle,omitempty"`
	ImageURL string         `json:"image_url,omitempty"`

	Provider   core.Provider           `json:"provider,omitempty"`
	ExternalID core.ProviderExternalID `json:"external_id,omitempty"`
}

type FavoriteRequest struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	ImageURL string `json:"image_url"`

	Provider   core.Provider           `json:"provider,omitempty"`
	ExternalID core.ProviderExternalID `json:"external_id,omitempty"`
}

type SearchHistoryResponse httpserver.List[SearchHistoryItemDTO]

type FavoritesResponse httpserver.List[FavoriteDTO]

type RecordSearchHistoryRequest struct {
	Query string `json:"query"`
}

type FindQuery struct {
	Q string `query:"q" required:"true" maxLength:"200" maxWords:"32"`
}

type FindResponse struct {
	SearchID  core.SearchID    `json:"search_id"`
	Query     string           `json:"query"`
	TopResult *FoundItemDTO    `json:"top_result,omitempty"`
	Sections  []FindSectionDTO `json:"sections"`
}

type FindSectionDTO struct {
	Kind    ResultKindName `json:"kind"`
	Items   []FoundItemDTO `json:"items"`
	HasMore bool           `json:"has_more"`
}

type FoundItemDTO struct {
	Kind            ResultKindName `json:"kind"`
	Title           string         `json:"title"`
	Artists         []string       `json:"artists"`
	Album           string         `json:"album,omitempty"`
	DurationSeconds int            `json:"duration_seconds,omitempty"`
	Year            int            `json:"year,omitempty"`
	Explicit        bool           `json:"explicit"`
	ImageURL        string         `json:"image_url,omitempty"`
	Sources         []ProviderLink `json:"sources"`
	IdentityKey     string         `json:"identity_key"`
	FavoriteKey     string         `json:"favorite_key"`
}

type ArtistPageResponse struct {
	Artist   ArtistAboutDTO      `json:"artist"`
	Sections []ArtistSectionDTO  `json:"sections"`
	Partial  []ArtistSectionKind `json:"partial"`
}

type ArtistAboutDTO struct {
	ImageURL    string           `json:"image_url,omitempty"`
	Description string           `json:"description,omitempty"`
	Audience    string           `json:"audience,omitempty"`
	Views       int64            `json:"views,omitempty"`
	Area        string           `json:"area,omitempty"`
	Genres      []string         `json:"genres"`
	Rating      *ArtistRatingDTO `json:"rating,omitempty"`
}

type ArtistRatingDTO struct {
	Value float64 `json:"value"`
	Votes int     `json:"votes"`
}

type AlbumPageResponse struct {
	Album  AlbumDTO        `json:"album"`
	Tracks []AlbumTrackDTO `json:"tracks"`
}

type AlbumDTO struct {
	Title       string           `json:"title"`
	Artists     []string         `json:"artists"`
	Year        int              `json:"year,omitempty"`
	ReleaseType AlbumReleaseType `json:"release_type,omitempty"`
	Explicit    bool             `json:"explicit"`
	ImageURL    string           `json:"image_url,omitempty"`
	Label       string           `json:"label,omitempty"`
	Genres      []string         `json:"genres"`
	Rating      *AlbumRatingDTO  `json:"rating,omitempty"`
	Copyright   string           `json:"copyright,omitempty"`
	Sources     []ProviderLink   `json:"sources"`
	IdentityKey string           `json:"identity_key"`
}

type AlbumRatingDTO struct {
	Value float64 `json:"value"`
	Votes int     `json:"votes"`
}

type AlbumTrackDTO struct {
	Title           string         `json:"title"`
	Artists         []string       `json:"artists"`
	DurationSeconds int            `json:"duration_seconds,omitempty"`
	TrackNumber     int            `json:"track_number,omitempty"`
	Explicit        bool           `json:"explicit"`
	Sources         []ProviderLink `json:"sources"`
	Owned           *OwnedTrackDTO `json:"owned,omitempty"`
}

type OwnedTrackDTO struct {
	TrackID core.OwnedTrackID           `json:"track_id"`
	Status  music.AcquisitionStatusName `json:"status"`
}

type ArtistSectionDTO struct {
	Kind  ArtistSectionKind `json:"kind"`
	Items []FoundItemDTO    `json:"items"`
}

type artistUnreleasedPageQuery struct {
	Q     string `query:"q" maxLength:"200" description:"Keeps only the songs whose title contains this text, ignoring case, accents and punctuation. Empty means no filter."`
	Limit int    `query:"limit" minimum:"1" maximum:"1000" description:"The most songs to send. Absent sends every song; count is the number before the limit."`
}

type UnreleasedPageResponse struct {
	Items   []UnreleasedSongDTO `json:"items"`
	Count   int                 `json:"count"`
	Pending bool                `json:"pending"`
}

type UnreleasedHitsResponse struct {
	Items []UnreleasedSongDTO `json:"items"`
}

type UnreleasedSongDTO struct {
	Title            string                  `json:"title"`
	IdentityKey      string                  `json:"identity_key"`
	BestVersionTitle string                  `json:"best_version_title"`
	ArtistName       string                  `json:"artist_name,omitempty"`
	AudioLinks       []AudioLinkDTO          `json:"audio_links"`
	OpenURL          string                  `json:"open_url,omitempty"`
	OpenHost         string                  `json:"open_host,omitempty"`
	GeniusURL        string                  `json:"genius_url,omitempty"`
	HasMedia         bool                    `json:"has_media"`
	ReleaseDate      string                  `json:"release_date,omitempty"`
	Quality          string                  `json:"quality,omitempty" format:"text"`
	OffStreaming     bool                    `json:"off_streaming"`
	CoverURL         string                  `json:"cover_url,omitempty"`
	Versions         []UnreleasedSongVersion `json:"versions"`
	Owned            *OwnedTrackDTO          `json:"owned,omitempty"`
}

type UnreleasedSongVersion struct {
	Title      string         `json:"title"`
	Label      string         `json:"label,omitempty"`
	Quality    string         `json:"quality,omitempty" format:"text"`
	OpenURL    string         `json:"open_url,omitempty"`
	OpenHost   string         `json:"open_host,omitempty"`
	AudioLinks []AudioLinkDTO `json:"audio_links"`
}

package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/event"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/httpserver"
	"altune/api/shared/music"
	"encoding/json"
	"fmt"

	"github.com/swaggest/jsonschema-go"
)

type searchHistoryQuery struct {
	Limit int `query:"limit" default:"10" minimum:"0" maximum:"100" description:"0 selects the default page size."`
}

type textQuery struct {
	Q string `query:"q"`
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

type SearchHistoryItemDTO struct {
	Query      string `json:"query"`
	QueryNorm  string `json:"query_norm"`
	ExecutedAt string `json:"executed_at"`
}

type EventPayloadDTO event.EventPayload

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
			event.PayloadKeySessionId:       {Type: "string"},
			event.PayloadKeyResultSignature: {Type: "string"},
			event.PayloadKeyDwellMs:         {Type: "number"},
			event.PayloadKeyTailNoiseTop5:   {Type: "number"},
			event.PayloadKeyZeroResult:      {Type: "boolean"},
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
	for _, name := range event.ClientSubmittableTypeNames() {
		s.Enum = append(s.Enum, name)
	}
	for _, name := range event.LegacyTypeNames() {
		s.Enum = append(s.Enum, name)
	}
	return s, nil
}

type discoveryEventCorrelationID string

type DiscoveryEventRequest struct {
	Type             EventTypeName               `json:"type"`
	SearchID         event.SearchID              `json:"search_id"`
	EventID          event.EventID               `json:"event_id"`
	CorrelationID    discoveryEventCorrelationID `json:"correlation_id"`
	ClientOccurredAt string                      `json:"client_occurred_at"`
	Payload          EventPayloadDTO             `json:"payload"`
	IgnoredQueryNorm string                      `json:"query_norm"`
}

type authFailureRequest struct {
	Reason     *string `json:"reason"`
	AppVersion *string `json:"app_version"`
}

type AudioLinkDTO struct {
	Provider   core.Provider           `json:"provider"`
	ExternalID core.ProviderExternalID `json:"external_id"`
	URL        string                  `json:"url"`
}

func audioLinkDTOs(links []unreleased.AudioLink) []AudioLinkDTO {
	out := make([]AudioLinkDTO, len(links))
	for i, l := range links {
		out[i] = AudioLinkDTO{Provider: core.Provider(l.Provider), ExternalID: l.ExternalID, URL: l.URL}
	}
	return out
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
	SearchID  event.SearchID   `json:"search_id"`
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
	Owned           *OwnedTrackDTO `json:"owned,omitempty"`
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
	FavoriteKey string           `json:"favorite_key"`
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
	TrackID OwnedTrackID                `json:"track_id"`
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

type OwnedTrackID string

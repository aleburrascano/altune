package handler

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/shared/httpserver"
	"altune/api/shared/music"
	"time"

	"github.com/google/uuid"
)

type PlaylistSortName string

const (
	PlaylistSortNameRecent PlaylistSortName = "recent"
	PlaylistSortNameAZ     PlaylistSortName = "az"
)

type libraryPageQuery struct {
	Sort   string `query:"sort"`
	Search string `query:"q"`
	Limit  int    `query:"limit" minimum:"0" maximum:"2000" description:"Page size; 0 selects the default page size of 50."`
	Offset int    `query:"offset" minimum:"0" maximum:"2147483647"`
}

type albumsPageQuery struct {
	Sort      string `query:"sort"`
	Search    string `query:"q"`
	ArtistKey string `query:"artist_key"`
	Limit     int    `query:"limit" minimum:"0" maximum:"2000" description:"Page size; 0 selects the default page size of 50."`
	Offset    int    `query:"offset" minimum:"0" maximum:"2147483647"`
}

type tracksPageQuery struct {
	Sort      string `query:"sort"`
	Search    string `query:"q"`
	AlbumKey  string `query:"album_key"`
	ArtistKey string `query:"artist_key"`
	Limit     int    `query:"limit" minimum:"0" maximum:"2000" description:"Page size; 0 selects the default page size of 50."`
	Offset    int    `query:"offset" minimum:"0" maximum:"2147483647"`
}

type featuringQuery struct {
	Name     string        `query:"name"`
	MBID     core.MBID     `query:"mbid"`
	DeezerID core.DeezerID `query:"deezer_id" minimum:"1" maximum:"9007199254740991"`
}

type backfillQuery struct {
	Limit  int `query:"limit" minimum:"0" maximum:"2000" description:"Accepted and ignored; the backfill pages by offset."`
	Offset int `query:"offset" minimum:"0" maximum:"2147483647"`
}

type rawTrackID string

type playlistPageQuery struct {
	Sort   PlaylistSortName `query:"sort"`
	Search string           `query:"q"`
	Limit  int              `query:"limit" minimum:"0" maximum:"2000" description:"Page size; 0 selects the default page size of 50."`
	Offset int              `query:"offset" minimum:"0" maximum:"2147483647"`
}

type resolveAudioURLsRequest struct {
	TrackIDs []rawTrackID `json:"track_ids"`
}

type audioURLDTO struct {
	TrackID   uuid.UUID `json:"track_id"`
	URL       string    `json:"url"`
	Version   string    `json:"version"`
	ExpiresAt string    `json:"expires_at"`
}

type resolveAudioURLsResponse struct {
	URLs            []audioURLDTO `json:"urls"`
	PrefetchEnabled bool          `json:"prefetch_enabled"`
}

type AlbumGroupDTO struct {
	Key               string  `json:"key"`
	IdentityKey       string  `json:"identity_key"`
	Album             string  `json:"album"`
	Artist            string  `json:"artist"`
	ArtworkURL        *string `json:"artwork_url"`
	Year              *int    `json:"year"`
	TrackCount        int     `json:"track_count"`
	MostRecentAddedAt string  `json:"most_recent_added_at"`
}

type ArtistGroupDTO struct {
	Key               string  `json:"key"`
	IdentityKey       string  `json:"identity_key"`
	Artist            string  `json:"artist"`
	ArtworkURL        *string `json:"artwork_url"`
	TrackCount        int     `json:"track_count"`
	MostRecentAddedAt string  `json:"most_recent_added_at"`
}

type ListAlbumsResponse httpserver.List[AlbumGroupDTO]

type ListArtistsResponse httpserver.List[ArtistGroupDTO]

type ListPlaylistsResponse httpserver.List[PlaylistResponse]

type ListFeaturingResponse httpserver.List[TrackResponse]

type CreatePlaylistRequest struct {
	Name string `json:"name"`
}

type RenamePlaylistRequest struct {
	Name string `json:"name"`
}

type AddTrackToPlaylistRequest struct {
	TrackID uuid.UUID `json:"track_id"`
}

type AddTracksToPlaylistRequest struct {
	TrackIDs []uuid.UUID `json:"track_ids"`
}

type AddTracksToPlaylistResponse struct {
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}

type RemoveTracksFromPlaylistRequest struct {
	TrackIDs []uuid.UUID `json:"track_ids"`
}

type RemoveTracksFromPlaylistResponse struct {
	Removed int `json:"removed"`
}

type ReorderTracksRequest struct {
	TrackIDs []uuid.UUID `json:"track_ids"`
}

type PlaylistResponse struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	TrackCount         int       `json:"track_count"`
	PreviewArtworkURLs []string  `json:"preview_artwork_urls"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type PlaylistDetailResponse struct {
	PlaylistResponse
	TotalDurationSeconds float64         `json:"total_duration_seconds"`
	Tracks               []TrackResponse `json:"tracks"`
}

func playlistToResponse(p *core.Playlist, trackCount int, artworkURLs []string) PlaylistResponse {
	if artworkURLs == nil {
		artworkURLs = []string{}
	}
	return PlaylistResponse{
		ID:                 p.ID.UUID(),
		Name:               p.Name,
		TrackCount:         trackCount,
		PreviewArtworkURLs: artworkURLs,
		CreatedAt:          p.CreatedAt.UTC(),
		UpdatedAt:          p.UpdatedAt.UTC(),
	}
}

type SetTrackNumberRequest struct {
	TrackNumber int `json:"track_number"`
}

type CreateTrackRequest struct {
	Title           string                  `json:"title"`
	Artist          string                  `json:"artist"`
	Album           *string                 `json:"album,omitempty"`
	DurationSeconds *float64                `json:"duration_seconds,omitempty"`
	ArtworkURL      *string                 `json:"artwork_url,omitempty"`
	ISRC            *string                 `json:"isrc,omitempty"`
	Year            *int                    `json:"year,omitempty"`
	Genre           *string                 `json:"genre,omitempty"`
	AlbumArtist     *string                 `json:"album_artist,omitempty"`
	TrackNumber     *int                    `json:"track_number,omitempty"`
	FeaturedArtists []FeaturedArtistRequest `json:"featured_artists,omitempty"`
	SourceURL       *string                 `json:"source_url,omitempty"`
	MBID            *core.MBID              `json:"mbid,omitempty"`
	Explicit        *bool                   `json:"explicit,omitempty"`
	Sources         []CatalogSourceRequest  `json:"sources,omitempty"`
}

type CatalogSourceRequest struct {
	Provider   string          `json:"provider"`
	ExternalID core.ExternalID `json:"external_id"`
}

type TrackResponse = TrackDTO

type ListTracksResponse struct {
	Items   []TrackResponse `json:"items"`
	Total   int             `json:"total"`
	Limit   int             `json:"limit"`
	Offset  int             `json:"offset"`
	HasMore bool            `json:"has_more"`
}

func tracksToDTO(tracks []*core.Track) []TrackResponse {
	out := make([]TrackResponse, len(tracks))
	for i, t := range tracks {
		out[i] = TrackToDTO(t)
	}
	return out
}

type TrackStatusResponse struct {
	ID             uuid.UUID                   `json:"id"`
	DownloadStatus music.AcquisitionStatusName `json:"acquisition_status"`
	FailureReason  *string                     `json:"failure_reason,omitempty" format:"text"`
	ServerFacts    *AcquisitionFactsResponse   `json:"server_facts,omitempty"`
	Attempt        int                         `json:"attempt,omitempty"`
	IsRunning      bool                        `json:"is_running,omitempty"`
}

type AcquisitionFactsResponse struct {
	CompletedAt     time.Time `json:"completed_at"`
	ElapsedMs       int64     `json:"elapsed_ms"`
	QueueWaitMs     *int64    `json:"queue_wait_ms,omitempty"`
	SearchMs        *int64    `json:"search_ms,omitempty"`
	SelectMs        *int64    `json:"select_ms,omitempty"`
	DownloadMs      *int64    `json:"download_ms,omitempty"`
	VerifyMs        *int64    `json:"verify_ms,omitempty"`
	TagMs           *int64    `json:"tag_ms,omitempty"`
	StoreMs         *int64    `json:"store_ms,omitempty"`
	UpdateTrackMs   *int64    `json:"update_track_ms,omitempty"`
	SourceCodec     *string   `json:"source_codec,omitempty" format:"text"`
	SourceKbps      *int      `json:"source_kbps,omitempty"`
	TargetSeconds   *float64  `json:"target_seconds,omitempty"`
	MeasuredSeconds *float64  `json:"measured_seconds,omitempty"`
	StoredBytes     *int64    `json:"stored_bytes,omitempty"`
}

func acquisitionFactsToDTO(facts core.AcquisitionFacts) *AcquisitionFactsResponse {
	stage := func(name core.StageName) *int64 {
		ms, ok := facts.Stage(name)
		if !ok {
			return nil
		}
		return &ms
	}
	positive := func(text string) *string {
		if text == "" {
			return nil
		}
		return &text
	}
	return &AcquisitionFactsResponse{
		CompletedAt:     facts.CompletedAt,
		ElapsedMs:       facts.ElapsedMs,
		QueueWaitMs:     stage(core.StageQueue),
		SearchMs:        stage(core.StageSearch),
		SelectMs:        stage(core.StageSelect),
		DownloadMs:      stage(core.StageDownload),
		VerifyMs:        stage(core.StageIdentity),
		TagMs:           stage(core.StageTag),
		StoreMs:         stage(core.StageStore),
		UpdateTrackMs:   stage(core.StageUpdateTrack),
		SourceCodec:     positive(facts.SourceCodec),
		SourceKbps:      positiveInt(facts.SourceKbps),
		TargetSeconds:   positiveFloat(facts.TargetSeconds),
		MeasuredSeconds: positiveFloat(facts.MeasuredSeconds),
		StoredBytes:     positiveInt64(facts.StoredBytes),
	}
}

func positiveInt(n int) *int {
	if n <= 0 {
		return nil
	}
	return &n
}

func positiveInt64(n int64) *int64 {
	if n <= 0 {
		return nil
	}
	return &n
}

func positiveFloat(n float64) *float64 {
	if n <= 0 {
		return nil
	}
	return &n
}

type FeaturedArtistRequest struct {
	Name     string         `json:"name"`
	MBID     *core.MBID     `json:"mbid,omitempty"`
	DeezerID *core.DeezerID `json:"deezer_id,omitempty"`
}

func domainFeaturedFromDTOs(dtos []FeaturedArtistRequest) []core.FeaturedArtist {
	if len(dtos) == 0 {
		return nil
	}
	out := make([]core.FeaturedArtist, 0, len(dtos))
	for _, d := range dtos {
		mbid := core.MBID("")
		if d.MBID != nil {
			mbid = *d.MBID
		}
		deezerID := core.DeezerID(0)
		if d.DeezerID != nil {
			deezerID = *d.DeezerID
		}
		if fa, ok := core.NewFeaturedArtist(d.Name, mbid, deezerID); ok {
			out = append(out, fa)
		}
	}
	return out
}

type TrackDTO struct {
	ID              uuid.UUID                   `json:"id"`
	Title           string                      `json:"title"`
	Artist          string                      `json:"artist"`
	IdentityKey     string                      `json:"identity_key"`
	AlbumKey        *string                     `json:"album_identity_key,omitempty"`
	ArtistKey       string                      `json:"artist_identity_key,omitempty"`
	Album           *string                     `json:"album"`
	DurationSeconds *float64                    `json:"duration_seconds"`
	AddedAt         time.Time                   `json:"added_at"`
	DownloadStatus  music.AcquisitionStatusName `json:"acquisition_status"`
	ArtworkURL      *string                     `json:"artwork_url"`
	Year            *int                        `json:"year,omitempty"`
	Genre           *string                     `json:"genre,omitempty"`
	TrackNumber     *int                        `json:"track_number,omitempty"`
	AlbumArtist     *string                     `json:"album_artist,omitempty"`
	ISRC            *string                     `json:"isrc,omitempty"`
	FailureReason   *string                     `json:"failure_reason,omitempty" format:"text"`
	FailureMessage  *string                     `json:"failure_message,omitempty"`
	FeaturedArtists []FeaturedArtistDTO         `json:"featured_artists,omitempty"`

	AudioRef *string `json:"-"`
}

type FeaturedArtistDTO struct {
	Name     string         `json:"name"`
	MBID     *core.MBID     `json:"mbid,omitempty"`
	DeezerID *core.DeezerID `json:"deezer_id,omitempty"`
}

func TrackToDTO(t *core.Track) TrackDTO {
	var album, albumKey *string
	if name := t.Album(); name != "" {
		album = &name
		key := music.AlbumIdentityKey(name, t.AlbumGroupArtist())
		albumKey = &key
	}
	var failureMessage *string
	if t.DownloadStatus() == core.AcquisitionFailed {
		msg := core.FailureMessage(t.FailureReason())
		failureMessage = &msg
	}
	return TrackDTO{
		ID:              t.ID().UUID(),
		Title:           t.Title(),
		Artist:          t.Artist(),
		IdentityKey:     music.TrackIdentityKey(t.Title(), t.Artist()),
		AlbumKey:        albumKey,
		ArtistKey:       music.ArtistIdentityKey(t.Artist()),
		Album:           album,
		DurationSeconds: t.Duration().OptionalSeconds(),
		AddedAt:         t.AddedAt(),
		DownloadStatus:  t.DownloadStatus().Wire(),
		ArtworkURL:      t.ArtworkURL(),
		Year:            t.Year(),
		Genre:           t.Genre(),
		TrackNumber:     t.TrackNumber(),
		AlbumArtist:     t.AlbumArtist(),
		ISRC:            t.ISRC(),
		AudioRef:        t.AudioRef(),
		FailureReason:   t.FailureReason(),
		FailureMessage:  failureMessage,
		FeaturedArtists: FeaturedToDTOs(t.FeaturedArtists()),
	}
}

func FeaturedToDTOs(feats []core.FeaturedArtist) []FeaturedArtistDTO {
	if len(feats) == 0 {
		return nil
	}
	out := make([]FeaturedArtistDTO, 0, len(feats))
	for _, f := range feats {
		dto := FeaturedArtistDTO{Name: f.Name}
		if f.MBID != "" {
			mbid := f.MBID
			dto.MBID = &mbid
		}
		if f.DeezerID != 0 {
			id := f.DeezerID
			dto.DeezerID = &id
		}
		out = append(out, dto)
	}
	return out
}

type BackfillFeaturedResponse struct {
	Scanned    int  `json:"scanned"`
	Updated    int  `json:"updated"`
	Failed     int  `json:"failed"`
	Truncated  bool `json:"truncated"`
	NextOffset int  `json:"next_offset"`
}

func backfillResponse(r *shell.BackfillFeaturedResult) BackfillFeaturedResponse {
	return BackfillFeaturedResponse{Scanned: r.Scanned, Updated: r.Updated, Failed: r.Failed, Truncated: r.Truncated, NextOffset: r.NextOffset}
}

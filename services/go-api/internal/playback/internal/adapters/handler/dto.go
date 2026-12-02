package handler

import (
	"altune/go-api/internal/playback/internal/domain"
	"altune/go-api/internal/playback/internal/ports"
	"altune/go-api/internal/playback/internal/service"
)

type saveQueueRequest struct {
	TrackIds     []domain.TrackID    `json:"track_ids"`
	CurrentIdx   int                 `json:"current_index"`
	PositionMs   int64               `json:"position_ms"`
	Shuffled     bool                `json:"shuffled"`
	RepeatMode   string              `json:"repeat_mode"`
	SourceId     domain.SourceID     `json:"source_id"`
	Source       *queueSourceRequest `json:"source"`
	NaturalOrder []domain.TrackID    `json:"natural_order"`
}

type saveQueuePositionRequest struct {
	CurrentIdx     int            `json:"current_index"`
	CurrentTrackId domain.TrackID `json:"current_track_id"`
	PositionMs     int64          `json:"position_ms"`
}

type queueSourceKind string

const (
	queueSourceKindLibrary  queueSourceKind = domain.SourceKindLibrary
	queueSourceKindPlaylist queueSourceKind = domain.SourceKindPlaylist
	queueSourceKindSearch   queueSourceKind = domain.SourceKindSearch
)

type queueSourceRequest struct {
	Kind       queueSourceKind   `json:"kind" required:"true"`
	PlaylistId domain.PlaylistID `json:"playlist_id"`
	Name       string            `json:"name"`
	Query      string            `json:"query"`
}

type queueSourceLibraryDTO struct {
	Kind string `json:"kind" const:"library"`
}

type queueSourcePlaylistDTO struct {
	Kind       string            `json:"kind" const:"playlist"`
	PlaylistId domain.PlaylistID `json:"playlist_id"`
	Name       string            `json:"name,omitempty"`
}

type queueSourceSearchDTO struct {
	Kind  string `json:"kind" const:"search"`
	Query string `json:"query,omitempty"`
}

type queueSourceDTO struct {
	library  *queueSourceLibraryDTO
	playlist *queueSourcePlaylistDTO
	search   *queueSourceSearchDTO
}

type queueStateResponse struct {
	TrackIds                []domain.TrackID      `json:"track_ids"`
	CurrentIdx              int                   `json:"current_index"`
	PositionMs              int64                 `json:"position_ms"`
	Shuffled                bool                  `json:"shuffled"`
	RepeatMode              string                `json:"repeat_mode"`
	SourceId                domain.SourceID       `json:"source_id"`
	Source                  *queueSourceDTO       `json:"source"`
	NaturalOrder            []domain.TrackID      `json:"natural_order"`
	CurrentTrack            *currentTrackResponse `json:"current_track,omitempty"`
	CurrentTrackUnavailable bool                  `json:"current_track_unavailable,omitempty"`
}

type currentTrackResponse struct {
	Id                domain.TrackID `json:"id"`
	Title             string         `json:"title"`
	Artist            string         `json:"artist"`
	ArtworkURL        *string        `json:"artwork_url"`
	DurationSeconds   *float64       `json:"duration_seconds"`
	AcquisitionStatus string         `json:"acquisition_status"`
}

func toResponse(view *service.ResumeView) queueStateResponse {
	state := view.State
	resp := queueStateResponse{
		TrackIds:     nonNil(state.TrackIds),
		CurrentIdx:   state.CurrentIdx,
		PositionMs:   state.PositionMs,
		Shuffled:     state.Shuffled,
		RepeatMode:   state.RepeatMode.String(),
		SourceId:     state.SourceId,
		Source:       sourceToDTO(domain.ParseQueueSource(state.SourceId)),
		NaturalOrder: nonNil(state.NaturalOrder),

		CurrentTrackUnavailable: view.CurrentTrackUnavailable,
	}
	if c := view.CurrentTrack; c != nil {
		resp.CurrentTrack = toCurrentTrackResponse(c)
	}
	return resp
}

func nonNil(values []domain.TrackID) []domain.TrackID {
	if values == nil {
		return []domain.TrackID{}
	}
	return values
}

func toCurrentTrackResponse(c *ports.NowPlayingTrack) *currentTrackResponse {
	return &currentTrackResponse{
		Id:                domain.TrackID(c.Id),
		Title:             c.Title,
		Artist:            c.Artist,
		ArtworkURL:        c.ArtworkURL,
		DurationSeconds:   c.DurationSeconds,
		AcquisitionStatus: c.AcquisitionStatus,
	}
}

func sourceFromDTO(dto *queueSourceRequest) domain.QueueSource {
	if dto == nil {
		return domain.QueueSource{}
	}
	return domain.QueueSource{
		Kind:       string(dto.Kind),
		PlaylistId: dto.PlaylistId,
		Name:       dto.Name,
		Query:      dto.Query,
	}
}

func sourceToDTO(source domain.QueueSource) *queueSourceDTO {
	return newQueueSourceDTO(source)
}

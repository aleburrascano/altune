package handler

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/music"
	"fmt"
)

type saveQueueRequest struct {
	TrackIds     []domain.TrackID    `json:"track_ids"`
	CurrentIdx   int                 `json:"current_index"`
	PositionMs   int64               `json:"position_ms"`
	Shuffled     bool                `json:"shuffled"`
	RepeatMode   string              `json:"repeat_mode"`
	SourceId     domain.SourceID     `json:"source_id"`
	Source       *queueSourceRequest `json:"source,omitempty"`
	NaturalOrder []domain.TrackID    `json:"natural_order"`
}

type saveQueuePositionRequest struct {
	CurrentIdx     int            `json:"current_index"`
	CurrentTrackId domain.TrackID `json:"current_track_id"`
	PositionMs     int64          `json:"position_ms"`
}

type repeatModeName string

const (
	repeatModeOff repeatModeName = "off"
	repeatModeAll repeatModeName = "all"
	repeatModeOne repeatModeName = "one"
)

func repeatModeToWire(mode domain.RepeatMode) repeatModeName {
	switch mode {
	case domain.RepeatAll:
		return repeatModeAll
	case domain.RepeatOne:
		return repeatModeOne
	case domain.RepeatOff:
		return repeatModeOff
	}
	return repeatModeOff
}

type queueSourceKind string

const (
	queueSourceKindLibrary  = queueSourceKind(domain.SourceKindLibrary)
	queueSourceKindPlaylist = queueSourceKind(domain.SourceKindPlaylist)
	queueSourceKindSearch   = queueSourceKind(domain.SourceKindSearch)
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

type queueStateResponse struct {
	TrackIds                []domain.TrackID      `json:"track_ids"`
	CurrentIdx              int                   `json:"current_index"`
	PositionMs              int64                 `json:"position_ms"`
	Shuffled                bool                  `json:"shuffled"`
	RepeatMode              repeatModeName        `json:"repeat_mode"`
	SourceId                *domain.SourceID      `json:"source_id,omitempty"`
	Source                  *queueSourceDTO       `json:"source,omitempty"`
	NaturalOrder            []domain.TrackID      `json:"natural_order"`
	CurrentTrack            *currentTrackResponse `json:"current_track,omitempty"`
	CurrentTrackUnavailable bool                  `json:"current_track_unavailable,omitempty"`
}

type currentTrackResponse struct {
	Id                domain.TrackID              `json:"id"`
	Title             string                      `json:"title"`
	Artist            string                      `json:"artist"`
	ArtworkURL        *string                     `json:"artwork_url"`
	DurationSeconds   *float64                    `json:"duration_seconds"`
	AcquisitionStatus music.AcquisitionStatusName `json:"acquisition_status"`
}

func toResponse(view *service.ResumeView) queueStateResponse {
	state := view.State
	resp := queueStateResponse{
		TrackIds:     nonNil(state.TrackIds),
		CurrentIdx:   state.CurrentIdx,
		PositionMs:   state.PositionMs,
		Shuffled:     state.Shuffled,
		RepeatMode:   repeatModeToWire(state.RepeatMode),
		SourceId:     &state.SourceId,
		Source:       newQueueSourceDTO(domain.ParseQueueSource(state.SourceId)),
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
		Id:                domain.TrackID(c.Id.String()),
		Title:             c.Title,
		Artist:            c.Artist,
		ArtworkURL:        c.ArtworkURL,
		DurationSeconds:   c.DurationSeconds,
		AcquisitionStatus: music.AcquisitionStatusName(c.AcquisitionStatus),
	}
}

func saveQueueInput(body saveQueueRequest) (service.SaveQueueStateInput, error) {
	if body.Source != nil && body.Source.Kind == "" {
		return service.SaveQueueStateInput{}, domain.UnknownSourceKindError("")
	}
	sourceId, err := domain.FormatQueueSource(sourceFromDTO(body.Source), body.SourceId)
	if err != nil {
		return service.SaveQueueStateInput{}, fmt.Errorf("invalid queue source: %w", err)
	}
	repeatMode, err := domain.ParseRepeatMode(body.RepeatMode)
	if err != nil {
		return service.SaveQueueStateInput{}, fmt.Errorf("invalid repeat mode: %w", err)
	}
	return service.SaveQueueStateInput{
		TrackIds:     body.TrackIds,
		CurrentIdx:   body.CurrentIdx,
		PositionMs:   body.PositionMs,
		Shuffled:     body.Shuffled,
		RepeatMode:   repeatMode,
		SourceId:     sourceId,
		NaturalOrder: body.NaturalOrder,
	}, nil
}

func sourceFromDTO(dto *queueSourceRequest) domain.QueueSource {
	if dto == nil {
		return domain.QueueSource{}
	}
	return domain.QueueSource{
		Kind:       domain.SourceKind(dto.Kind),
		PlaylistId: dto.PlaylistId,
		Name:       dto.Name,
		Query:      dto.Query,
	}
}

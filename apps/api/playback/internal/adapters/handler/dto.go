package handler

import (
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/shared/music"
	"fmt"
)

type saveQueueRequest struct {
	TrackIds     []core.TrackID      `json:"track_ids"`
	CurrentIdx   int                 `json:"current_index"`
	PositionMs   int64               `json:"position_ms"`
	Shuffled     bool                `json:"shuffled"`
	RepeatMode   string              `json:"repeat_mode"`
	SourceId     core.SourceID       `json:"source_id"`
	Source       *queueSourceRequest `json:"source,omitempty"`
	NaturalOrder []core.TrackID      `json:"natural_order"`
}

type saveQueuePositionRequest struct {
	CurrentIdx     int          `json:"current_index"`
	CurrentTrackId core.TrackID `json:"current_track_id"`
	PositionMs     int64        `json:"position_ms"`
}

type repeatModeName string

const (
	repeatModeOff repeatModeName = "off"
	repeatModeAll repeatModeName = "all"
	repeatModeOne repeatModeName = "one"
)

func repeatModeToWire(mode core.RepeatMode) repeatModeName {
	switch mode {
	case core.RepeatAll:
		return repeatModeAll
	case core.RepeatOne:
		return repeatModeOne
	case core.RepeatOff:
		return repeatModeOff
	}
	return repeatModeOff
}

type queueSourceKind string

const (
	queueSourceKindLibrary  = queueSourceKind(core.SourceKindLibrary)
	queueSourceKindPlaylist = queueSourceKind(core.SourceKindPlaylist)
	queueSourceKindSearch   = queueSourceKind(core.SourceKindSearch)
)

type queueSourceRequest struct {
	Kind       queueSourceKind `json:"kind" required:"true"`
	PlaylistId core.PlaylistID `json:"playlist_id"`
	Name       string          `json:"name"`
	Query      string          `json:"query"`
}

type queueSourceLibraryDTO struct {
	Kind string `json:"kind" const:"library"`
}

type queueSourcePlaylistDTO struct {
	Kind       string          `json:"kind" const:"playlist"`
	PlaylistId core.PlaylistID `json:"playlist_id"`
	Name       string          `json:"name,omitempty"`
}

type queueSourceSearchDTO struct {
	Kind  string `json:"kind" const:"search"`
	Query string `json:"query,omitempty"`
}

type queueStateResponse struct {
	TrackIds                []core.TrackID        `json:"track_ids"`
	CurrentIdx              int                   `json:"current_index"`
	PositionMs              int64                 `json:"position_ms"`
	Shuffled                bool                  `json:"shuffled"`
	RepeatMode              repeatModeName        `json:"repeat_mode"`
	SourceId                *core.SourceID        `json:"source_id,omitempty"`
	Source                  *queueSourceDTO       `json:"source,omitempty"`
	NaturalOrder            []core.TrackID        `json:"natural_order"`
	CurrentTrack            *currentTrackResponse `json:"current_track,omitempty"`
	CurrentTrackUnavailable bool                  `json:"current_track_unavailable,omitempty"`
}

type currentTrackResponse struct {
	Id                core.TrackID                `json:"id"`
	Title             string                      `json:"title"`
	Artist            string                      `json:"artist"`
	ArtworkURL        *string                     `json:"artwork_url"`
	DurationSeconds   *float64                    `json:"duration_seconds"`
	AcquisitionStatus music.AcquisitionStatusName `json:"acquisition_status"`
}

func toResponse(view *shell.ResumeView) queueStateResponse {
	state := view.State
	resp := queueStateResponse{
		TrackIds:     nonNil(state.TrackIds),
		CurrentIdx:   state.CurrentIdx,
		PositionMs:   state.PositionMs,
		Shuffled:     state.Shuffled,
		RepeatMode:   repeatModeToWire(state.RepeatMode),
		SourceId:     &state.SourceId,
		Source:       newQueueSourceDTO(core.ParseQueueSource(state.SourceId)),
		NaturalOrder: nonNil(state.NaturalOrder),

		CurrentTrackUnavailable: view.CurrentTrackUnavailable,
	}
	if c := view.CurrentTrack; c != nil {
		resp.CurrentTrack = toCurrentTrackResponse(c)
	}
	return resp
}

func nonNil(values []core.TrackID) []core.TrackID {
	if values == nil {
		return []core.TrackID{}
	}
	return values
}

func toCurrentTrackResponse(c *ports.NowPlayingTrack) *currentTrackResponse {
	return &currentTrackResponse{
		Id:                core.TrackID(c.Id.String()),
		Title:             c.Title,
		Artist:            c.Artist,
		ArtworkURL:        c.ArtworkURL,
		DurationSeconds:   c.DurationSeconds,
		AcquisitionStatus: music.AcquisitionStatusName(c.AcquisitionStatus),
	}
}

func saveQueueInput(body saveQueueRequest) (shell.SaveQueueStateInput, error) {
	if body.Source != nil && body.Source.Kind == "" {
		return shell.SaveQueueStateInput{}, core.UnknownSourceKindError("")
	}
	sourceId, err := core.FormatQueueSource(sourceFromDTO(body.Source), body.SourceId)
	if err != nil {
		return shell.SaveQueueStateInput{}, fmt.Errorf("invalid queue source: %w", err)
	}
	repeatMode, err := core.ParseRepeatMode(body.RepeatMode)
	if err != nil {
		return shell.SaveQueueStateInput{}, fmt.Errorf("invalid repeat mode: %w", err)
	}
	return shell.SaveQueueStateInput{
		TrackIds:     body.TrackIds,
		CurrentIdx:   body.CurrentIdx,
		PositionMs:   body.PositionMs,
		Shuffled:     body.Shuffled,
		RepeatMode:   repeatMode,
		SourceId:     sourceId,
		NaturalOrder: body.NaturalOrder,
	}, nil
}

type lyricsQuery struct {
	Kind     string `query:"kind" required:"true"`
	Title    string `query:"title" required:"true"`
	Subtitle string `query:"subtitle"`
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

func lyricsResponseOf(a core.LyricsAnswer) LyricsResponseDTO {
	lines := make([]SyncedLineDTO, len(a.Lyrics.SyncedLines))
	for i, l := range a.Lyrics.SyncedLines {
		lines[i] = SyncedLineDTO{Timecode: l.Timecode, Line: l.Line, Milliseconds: l.Milliseconds, Duration: l.Duration}
	}
	return LyricsResponseDTO{
		Plain:       a.Lyrics.Plain,
		SyncedLines: lines,
		Writers:     append([]string{}, a.Lyrics.Writers...),
		Copyright:   a.Lyrics.Copyright,
		Degraded:    a.Degraded,
	}
}

func sourceFromDTO(dto *queueSourceRequest) core.QueueSource {
	if dto == nil {
		return core.QueueSource{}
	}
	return core.QueueSource{
		Kind:       core.SourceKind(dto.Kind),
		PlaylistId: dto.PlaylistId,
		Name:       dto.Name,
		Query:      dto.Query,
	}
}

package events

import (
	"encoding/json"
	"fmt"
)

type Payload interface {
	EventType() EventType
}

type Subjected interface {
	Subject() string
}

type TrackAddedToLibrary struct {
	TrackID string
	Track   json.RawMessage
}

func (TrackAddedToLibrary) EventType() EventType { return TypeTrackAddedToLibrary }

func (p TrackAddedToLibrary) Subject() string { return p.TrackID }

func (p TrackAddedToLibrary) MarshalJSON() ([]byte, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(p.Track, &fields); err != nil {
		return nil, fmt.Errorf("unmarshal track fields: %w", err)
	}
	id, err := json.Marshal(p.TrackID)
	if err != nil {
		return nil, fmt.Errorf("marshal track id: %w", err)
	}
	fields["track_id"] = id
	out, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}
	return out, nil
}

type TrackDeleted struct {
	correlated
	TrackID string `json:"track_id"`
}

func (TrackDeleted) EventType() EventType { return typeTrackDeleted }

func (p TrackDeleted) Subject() string { return p.TrackID }

type TrackAcquisitionStarted struct {
	correlated
	TrackID string `json:"track_id"`
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Attempt int    `json:"attempt,omitempty"`
}

func (TrackAcquisitionStarted) EventType() EventType { return TypeTrackAcquisitionStarted }

func (p TrackAcquisitionStarted) Subject() string { return p.TrackID }

type AcquisitionStage string

const (
	StageSearch      AcquisitionStage = "search"
	StageSelect      AcquisitionStage = "select"
	StageDownload    AcquisitionStage = "download"
	StageTag         AcquisitionStage = "tag"
	StageStore       AcquisitionStage = "store"
	StageUpdateTrack AcquisitionStage = "update_track"
)

type TrackAcquisitionProgress struct {
	correlated
	TrackID string           `json:"track_id"`
	Stage   AcquisitionStage `json:"stage"`
	Title   string           `json:"title"`
	Artist  string           `json:"artist"`
}

func (TrackAcquisitionProgress) EventType() EventType { return TypeTrackAcquisitionProgress }

func (p TrackAcquisitionProgress) Subject() string { return p.TrackID }

type TrackAcquisitionCompleted struct {
	correlated
	TrackID  string `json:"track_id"`
	AudioRef string `json:"audio_ref,omitempty"`
	Attempt  int    `json:"attempt,omitempty"`
}

func (TrackAcquisitionCompleted) EventType() EventType { return typeTrackAcquisitionCompleted }

func (p TrackAcquisitionCompleted) Subject() string { return p.TrackID }

type TrackAcquisitionFailed struct {
	correlated
	TrackID string `json:"track_id"`
	Reason  string `json:"reason" format:"text"`
	Attempt int    `json:"attempt,omitempty"`
}

func (TrackAcquisitionFailed) EventType() EventType { return TypeTrackAcquisitionFailed }

func (p TrackAcquisitionFailed) Subject() string { return p.TrackID }

type TrackReplaceFailed struct {
	correlated
	TrackID string `json:"track_id"`
	Reason  string `json:"reason" format:"text"`
	Attempt int    `json:"attempt,omitempty"`
}

func (TrackReplaceFailed) EventType() EventType { return TypeTrackReplaceFailed }

func (p TrackReplaceFailed) Subject() string { return p.TrackID }

type TrackAddedToPlaylist struct {
	correlated
	PlaylistID string `json:"playlist_id"`
	TrackID    string `json:"track_id"`
}

func (TrackAddedToPlaylist) EventType() EventType { return typeTrackAddedToPlaylist }

func (p TrackAddedToPlaylist) Subject() string { return p.TrackID }

type TrackRemovedFromPlaylist struct {
	correlated
	PlaylistID string `json:"playlist_id"`
	TrackID    string `json:"track_id"`
}

func (TrackRemovedFromPlaylist) EventType() EventType { return typeTrackRemovedFromPlaylist }

func (p TrackRemovedFromPlaylist) Subject() string { return p.TrackID }

type TracksAddedToPlaylist struct {
	correlated
	PlaylistID string   `json:"playlist_id"`
	TrackIDs   []string `json:"track_ids"`
}

func (TracksAddedToPlaylist) EventType() EventType { return typeTracksAddedToPlaylist }

type TracksRemovedFromPlaylist struct {
	correlated
	PlaylistID string   `json:"playlist_id"`
	TrackIDs   []string `json:"track_ids"`
}

func (TracksRemovedFromPlaylist) EventType() EventType { return typeTracksRemovedFromPlaylist }

type PlaylistReordered struct {
	correlated
	PlaylistID string   `json:"playlist_id"`
	TrackIDs   []string `json:"track_ids"`
}

func (PlaylistReordered) EventType() EventType { return typePlaylistReordered }

type PlaylistCreated struct {
	correlated
	PlaylistID string `json:"playlist_id"`
	Name       string `json:"name"`
}

func (PlaylistCreated) EventType() EventType { return typePlaylistCreated }

type PlaylistDeleted struct {
	correlated
	PlaylistID string `json:"playlist_id"`
}

func (PlaylistDeleted) EventType() EventType { return typePlaylistDeleted }

type PlaylistRenamed struct {
	correlated
	PlaylistID string `json:"playlist_id"`
	Name       string `json:"name"`
}

func (PlaylistRenamed) EventType() EventType { return TypePlaylistRenamed }

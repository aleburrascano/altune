package events

import (
	"altune/api/shared/apispec"

	"github.com/swaggest/jsonschema-go"
)

const trackSchema = "TrackDTO"

type StreamFrame struct{}

func (StreamFrame) UnionTag() string { return "event" }

func (StreamFrame) JSONSchemaOneOf() []any {
	return []any{
		trackAddedToLibraryFrame{},
		trackDeletedFrame{},
		trackAcquisitionStartedFrame{},
		trackAcquisitionProgressFrame{},
		trackAcquisitionCompletedFrame{},
		trackAcquisitionFailedFrame{},
		trackReplaceFailedFrame{},
		trackAddedToPlaylistFrame{},
		tracksAddedToPlaylistFrame{},
		trackRemovedFromPlaylistFrame{},
		tracksRemovedFromPlaylistFrame{},
		playlistCreatedFrame{},
		playlistDeletedFrame{},
		playlistRenamedFrame{},
		playlistReorderedFrame{},
		resyncFrame{},
	}
}

type trackAddedToLibraryData struct{}

func (trackAddedToLibraryData) JSONSchema() (jsonschema.Schema, error) {
	var trackID jsonschema.Schema
	trackID.AddType(jsonschema.String)
	trackID.WithFormat("uuid")
	var extra jsonschema.Schema
	extra.AddType(jsonschema.Object)
	var journey jsonschema.Schema
	journey.AddType(jsonschema.String)
	extra.Properties = map[string]jsonschema.SchemaOrBool{
		"track_id":         trackID.ToSchemaOrBool(),
		correlationIDField: journey.ToSchemaOrBool(),
	}
	extra.Required = []string{"track_id"}
	return apispec.Extends(trackSchema, extra), nil
}

type resyncData struct{}

type trackAddedToLibraryFrame struct {
	ID    string                  `json:"id"`
	Event string                  `json:"event" const:"track_added_to_library"`
	Data  trackAddedToLibraryData `json:"data"`
}

type trackDeletedFrame struct {
	ID    string       `json:"id"`
	Event string       `json:"event" const:"track_deleted"`
	Data  TrackDeleted `json:"data"`
}

type trackAcquisitionStartedFrame struct {
	ID    string                  `json:"id"`
	Event string                  `json:"event" const:"track_acquisition_started"`
	Data  TrackAcquisitionStarted `json:"data"`
}

type trackAcquisitionProgressFrame struct {
	ID    string                   `json:"id"`
	Event string                   `json:"event" const:"track_acquisition_progress"`
	Data  TrackAcquisitionProgress `json:"data"`
}

type trackAcquisitionCompletedFrame struct {
	ID    string                    `json:"id"`
	Event string                    `json:"event" const:"track_acquisition_completed"`
	Data  TrackAcquisitionCompleted `json:"data"`
}

type trackAcquisitionFailedFrame struct {
	ID    string                 `json:"id"`
	Event string                 `json:"event" const:"track_acquisition_failed"`
	Data  TrackAcquisitionFailed `json:"data"`
}

type trackReplaceFailedFrame struct {
	ID    string             `json:"id"`
	Event string             `json:"event" const:"track_replace_failed"`
	Data  TrackReplaceFailed `json:"data"`
}

type trackAddedToPlaylistFrame struct {
	ID    string               `json:"id"`
	Event string               `json:"event" const:"track_added_to_playlist"`
	Data  TrackAddedToPlaylist `json:"data"`
}

type tracksAddedToPlaylistFrame struct {
	ID    string                `json:"id"`
	Event string                `json:"event" const:"tracks_added_to_playlist"`
	Data  TracksAddedToPlaylist `json:"data"`
}

type trackRemovedFromPlaylistFrame struct {
	ID    string                   `json:"id"`
	Event string                   `json:"event" const:"track_removed_from_playlist"`
	Data  TrackRemovedFromPlaylist `json:"data"`
}

type tracksRemovedFromPlaylistFrame struct {
	ID    string                    `json:"id"`
	Event string                    `json:"event" const:"tracks_removed_from_playlist"`
	Data  TracksRemovedFromPlaylist `json:"data"`
}

type playlistCreatedFrame struct {
	ID    string          `json:"id"`
	Event string          `json:"event" const:"playlist_created"`
	Data  PlaylistCreated `json:"data"`
}

type playlistDeletedFrame struct {
	ID    string          `json:"id"`
	Event string          `json:"event" const:"playlist_deleted"`
	Data  PlaylistDeleted `json:"data"`
}

type playlistRenamedFrame struct {
	ID    string          `json:"id"`
	Event string          `json:"event" const:"playlist_renamed"`
	Data  PlaylistRenamed `json:"data"`
}

type playlistReorderedFrame struct {
	ID    string            `json:"id"`
	Event string            `json:"event" const:"playlist_reordered"`
	Data  PlaylistReordered `json:"data"`
}

type resyncFrame struct {
	Event string     `json:"event" const:"resync"`
	Data  resyncData `json:"data"`
}

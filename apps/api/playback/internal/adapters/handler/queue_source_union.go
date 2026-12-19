package handler

import (
	"altune/api/playback/internal/core"
	"altune/api/shared/apispec"
	"encoding/json"
	"errors"
	"fmt"
)

var _ apispec.Union = queueSourceDTO{}

var errEmptyQueueSource = errors.New("queue source holds no variant")

func newQueueSourceDTO(source core.QueueSource) *queueSourceDTO {
	switch source.Kind {
	case core.SourceKindLibrary:
		return &queueSourceDTO{library: &queueSourceLibraryDTO{Kind: string(core.SourceKindLibrary)}}
	case core.SourceKindPlaylist:
		return &queueSourceDTO{playlist: &queueSourcePlaylistDTO{
			Kind: string(core.SourceKindPlaylist), PlaylistId: source.PlaylistId, Name: source.Name,
		}}
	case core.SourceKindSearch:
		return &queueSourceDTO{search: &queueSourceSearchDTO{Kind: string(core.SourceKindSearch), Query: source.Query}}
	}
	return nil
}

type queueSourceDTO struct {
	library  *queueSourceLibraryDTO
	playlist *queueSourcePlaylistDTO
	search   *queueSourceSearchDTO
}

func (queueSourceDTO) UnionTag() string { return "kind" }

func (queueSourceDTO) JSONSchemaOneOf() []any {
	return []any{queueSourceLibraryDTO{}, queueSourcePlaylistDTO{}, queueSourceSearchDTO{}}
}

func (s queueSourceDTO) MarshalJSON() ([]byte, error) {
	var variant any
	switch {
	case s.library != nil:
		variant = s.library
	case s.playlist != nil:
		variant = s.playlist
	case s.search != nil:
		variant = s.search
	default:
		return nil, errEmptyQueueSource
	}
	out, err := json.Marshal(variant)
	if err != nil {
		return nil, fmt.Errorf("encode queue source: %w", err)
	}
	return out, nil
}

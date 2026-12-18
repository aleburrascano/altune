package handler

import (
	"altune/api/playback/internal/domain"
	"altune/api/shared/apispec"
	"encoding/json"
	"errors"
	"fmt"
)

var _ apispec.Union = queueSourceDTO{}

var errEmptyQueueSource = errors.New("queue source holds no variant")

func newQueueSourceDTO(source domain.QueueSource) *queueSourceDTO {
	switch source.Kind {
	case domain.SourceKindLibrary:
		return &queueSourceDTO{library: &queueSourceLibraryDTO{Kind: string(domain.SourceKindLibrary)}}
	case domain.SourceKindPlaylist:
		return &queueSourceDTO{playlist: &queueSourcePlaylistDTO{
			Kind: string(domain.SourceKindPlaylist), PlaylistId: source.PlaylistId, Name: source.Name,
		}}
	case domain.SourceKindSearch:
		return &queueSourceDTO{search: &queueSourceSearchDTO{Kind: string(domain.SourceKindSearch), Query: source.Query}}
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

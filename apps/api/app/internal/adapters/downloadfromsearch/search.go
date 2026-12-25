package downloadfromsearch

import (
	"altune/api/download"
	"altune/api/shared/music"
	"context"
	"fmt"
)

type recordingFinder interface {
	FindRecordings(ctx context.Context, text string, limit int) ([]music.RecordingIdentity, error)
}

type Search struct {
	finder recordingFinder
}

var _ download.RecordingSearch = Search{}

func NewSearch(f recordingFinder) Search {
	return Search{finder: f}
}

func (s Search) SearchRecordings(ctx context.Context, text string, limit int) ([]music.RecordingIdentity, error) {
	recordings, err := s.finder.FindRecordings(ctx, text, limit)
	if err != nil {
		return nil, fmt.Errorf("find recordings: %w", err)
	}
	return recordings, nil
}

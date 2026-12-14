package capture

import (
	"altune/api/search/internal/domain"
	"errors"
	"fmt"
	"io"
)

type recordingLine struct {
	ISRC  string   `json:"isrc"`
	MBIDs []string `json:"mbids"`
}

func ReadRecordings(in io.Reader) (domain.RecordingIndex, error) {
	lines, err := read[recordingLine](in)
	if errors.Is(err, errEmpty) {
		return nil, errors.New("recordings: the input holds no lines")
	}
	if err != nil {
		return nil, fmt.Errorf("recordings: %w", err)
	}
	index := domain.RecordingIndex{}
	for _, line := range lines {
		for _, mbid := range line.MBIDs {
			index.Add(line.ISRC, mbid)
		}
	}
	return index, nil
}

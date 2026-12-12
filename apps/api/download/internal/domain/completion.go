package domain

import (
	"altune/api/shared/music"
	"encoding/json"
)

type Completion struct {
	AudioRef           string
	ReplaceAudio       bool
	Duration           music.TrackLength
	ISRC               string
	Provenance         music.DownloadProvenance
	RejectedSourceKeys []string
	SourceURL          string
	Confidence         float64
	Evidence           json.RawMessage
	Relabel            *TrackLabel
	Events             []PipelineEvent
}

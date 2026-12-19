package core

import (
	"altune/api/shared/music"
	"encoding/json"
)

type Completion struct {
	AudioRef           AudioRef
	ReplaceAudio       bool
	Duration           music.TrackLength
	ISRC               ISRC
	Provenance         music.DownloadProvenance
	RejectedSourceKeys []SourceKey
	SourceURL          string
	Confidence         float64
	Evidence           json.RawMessage
	Relabel            *TrackLabel
	Events             []PipelineEvent
}

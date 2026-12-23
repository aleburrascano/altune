package evidence

import (
	"altune/api/download/internal/core"
	"encoding/json"
	"fmt"
	"time"
)

type acquisitionRecord struct {
	Verdict              string              `json:"verdict"`
	FingerprintScore     float64             `json:"acoustid_score"`
	DurationDeltaSeconds *float64            `json:"duration_delta_seconds"`
	Channel              string              `json:"channel"`
	Qualifiers           []string            `json:"qualifiers"`
	Resolved             bool                `json:"resolved"`
	SourceTitle          string              `json:"source_title"`
	ISRCSource           core.ProofSource    `json:"isrc_source"`
	SourceKind           core.SourceKind     `json:"source_kind"`
	PipelineGeneration   int                 `json:"pipeline_generation"`
	Grade                core.Grade          `json:"grade"`
	SourceFormatID       core.SourceFormatID `json:"source_format_id,omitempty"`
	SourceKbps           int                 `json:"source_kbps,omitempty"`
	CompletedAt          time.Time           `json:"completed_at,omitzero"`
}

func Write(evidence core.AcquisitionEvidence) (json.RawMessage, error) {
	raw, err := json.Marshal(acquisitionRecord(evidence))
	if err != nil {
		return nil, fmt.Errorf("encode acquisition evidence: %w", err)
	}
	return raw, nil
}

func Read(raw []byte) core.StoredEvidence {
	var stored acquisitionRecord
	if len(raw) == 0 {
		return core.StoredEvidence{}
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return core.StoredEvidence{Unreadable: fmt.Errorf("read acquisition evidence: %w", err)}
	}
	return core.StoredEvidence{Acquisition: core.AcquisitionEvidence(stored)}
}

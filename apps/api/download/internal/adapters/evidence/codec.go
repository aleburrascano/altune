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

type upgradeRecord struct {
	TriedAt                 time.Time `json:"upgrade_tried_at"`
	Tries                   int       `json:"upgrade_tries"`
	LastOutcome             string    `json:"upgrade_last_outcome"`
	BestAvailableGeneration int       `json:"best_available_generation"`
	BestAvailableReason     string    `json:"best_available_reason"`
	BestAvailableAt         time.Time `json:"best_available_at"`
	InPlaceGeneration       int       `json:"in_place_generation"`
	InPlaceAt               time.Time `json:"in_place_at"`
	InPlaceBasis            string    `json:"in_place_basis"`
	InPlaceBitErrorRate     float64   `json:"in_place_bit_error_rate"`
	InPlaceFailures         int       `json:"in_place_failures"`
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

func ReadUpgradeProgress(raw []byte) (core.UpgradeProgress, error) {
	var stored upgradeRecord
	if len(raw) == 0 {
		return core.UpgradeProgress{}, nil
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return core.UpgradeProgress{}, fmt.Errorf("read upgrade progress: %w", err)
	}
	return core.UpgradeProgress(stored), nil
}

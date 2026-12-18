package evidence

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"encoding/json"
	"fmt"
	"time"
)

type Codec struct{}

var _ ports.EvidenceCodec = Codec{}

func NewCodec() Codec { return Codec{} }

type acquisitionRecord struct {
	Verdict              string                `json:"verdict"`
	AcoustIDScore        float64               `json:"acoustid_score"`
	DurationDeltaSeconds *float64              `json:"duration_delta_seconds"`
	Channel              string                `json:"channel"`
	Qualifiers           []string              `json:"qualifiers"`
	Resolved             bool                  `json:"resolved"`
	SourceTitle          string                `json:"source_title"`
	ISRCSource           domain.ProofSource    `json:"isrc_source"`
	SourceKind           domain.SourceKind     `json:"source_kind"`
	PipelineGeneration   int                   `json:"pipeline_generation"`
	Grade                domain.Grade          `json:"grade"`
	SourceFormatID       domain.SourceFormatID `json:"source_format_id,omitempty"`
	SourceKbps           int                   `json:"source_kbps,omitempty"`
	CompletedAt          time.Time             `json:"completed_at,omitzero"`
}

type inPlaceRecord struct {
	Grade             domain.Grade          `json:"grade"`
	SourceKind        domain.SourceKind     `json:"source_kind"`
	InPlaceGeneration int                   `json:"in_place_generation"`
	SourceFormatID    domain.SourceFormatID `json:"source_format_id"`
	SourceKbps        int                   `json:"source_kbps"`
}

func (Codec) Encode(evidence domain.AcquisitionEvidence) (json.RawMessage, error) {
	raw, err := json.Marshal(acquisitionRecord(evidence))
	if err != nil {
		return nil, fmt.Errorf("marshal acquisition evidence: %w", err)
	}
	return raw, nil
}

func (Codec) Decode(raw json.RawMessage) (domain.AcquisitionEvidence, error) {
	var stored acquisitionRecord
	if err := json.Unmarshal(raw, &stored); err != nil {
		return domain.AcquisitionEvidence{}, fmt.Errorf("read acquisition evidence: %w", err)
	}
	return domain.AcquisitionEvidence(stored), nil
}

func (Codec) DecodeInPlace(raw json.RawMessage) (domain.InPlaceEvidence, error) {
	var stored inPlaceRecord
	if err := json.Unmarshal(raw, &stored); err != nil {
		return domain.InPlaceEvidence(stored), fmt.Errorf("read in-place evidence: %w", err)
	}
	return domain.InPlaceEvidence(stored), nil
}

var upgradeEvidenceKeys = []string{
	"upgrade_tried_at", "upgrade_tries", "upgrade_last_outcome",
	"best_available_generation", "best_available_reason", "best_available_at",
	"in_place_generation", "in_place_at", "in_place_basis", "in_place_bit_error_rate", "in_place_failures",
}

func (Codec) UpgradeHistory(raw json.RawMessage) (domain.UpgradeHistory, error) {
	object, err := decodeJSONObject(raw, "upgrade history")
	if err != nil {
		return domain.UpgradeHistory{}, err
	}
	var history domain.UpgradeHistory
	_, history.Tried = object["upgrade_tried_at"]
	if err := readOptionalField(object, "upgrade_tries", &history.Tries); err != nil {
		return domain.UpgradeHistory{}, err
	}
	if err := readOptionalField(object, "upgrade_last_outcome", &history.LastOutcome); err != nil {
		return domain.UpgradeHistory{}, err
	}
	return history, nil
}

func readOptionalField[T int | string](object map[string]json.RawMessage, key string, into *T) error {
	raw, ok := object[key]
	if !ok {
		return nil
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("read upgrade history field %s: %w", key, err)
	}
	return nil
}

func decodeJSONObject(raw json.RawMessage, what string) (map[string]json.RawMessage, error) {
	object := map[string]json.RawMessage{}
	if len(raw) == 0 {
		return object, nil
	}
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, fmt.Errorf("read %s: %w", what, err)
	}
	if object == nil {
		object = map[string]json.RawMessage{}
	}
	return object, nil
}

func (Codec) MergeUpgradeState(trackEvidence, state json.RawMessage) (json.RawMessage, error) {
	merged, err := decodeJSONObject(trackEvidence, "track evidence")
	if err != nil {
		return nil, err
	}
	for _, key := range upgradeEvidenceKeys {
		delete(merged, key)
	}
	overlay, err := decodeJSONObject(state, "upgrade state")
	if err != nil {
		return nil, err
	}
	for key, value := range overlay {
		merged[key] = value
	}
	if len(merged) == 0 && len(trackEvidence) == 0 {
		return trackEvidence, nil
	}
	out, err := json.Marshal(merged)
	if err != nil {
		return nil, fmt.Errorf("write merged evidence: %w", err)
	}
	return out, nil
}

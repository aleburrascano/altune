package domain

import (
	"altune/api/shared/ids"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

const LowBitrateSourceFormatID = MuxedFallbackFormatID

func SettledGrades() []Grade {
	return []Grade{GradeAUser, BestAvailable}
}

type UpgradeRow struct {
	Ready                   bool
	HasAudio                bool
	SourceURL               string
	Grade                   Grade
	SourceFormatID          SourceFormatID
	SourceKbps              int
	InPlaceGeneration       int
	BestAvailableGeneration int
	UpgradeTriedAt          *time.Time
	JobQueued               bool
}

type UpgradeRules struct {
	Generation          int
	RetryAfter          time.Duration
	MaxQueued           int
	QueuedUpgrades      int
	CheckInPlace        bool
	LowBitrateFloorKbps int
	Now                 time.Time
}

func UpgradeEligible(row UpgradeRow, rules UpgradeRules) bool {
	grade := row.Grade
	if grade == "" {
		grade = Ungraded
	}
	inPlaceDue := rules.CheckInPlace && row.InPlaceGeneration < rules.Generation
	return row.Ready &&
		row.HasAudio &&
		(row.SourceURL != "" || inPlaceDue) &&
		!row.JobQueued &&
		!slices.Contains(SettledGrades(), grade) &&
		(grade != GradeA || inPlaceDue || lowBitrate(row, rules)) &&
		row.BestAvailableGeneration < rules.Generation &&
		(row.UpgradeTriedAt == nil || row.UpgradeTriedAt.Before(rules.Now.Add(-rules.RetryAfter))) &&
		rules.QueuedUpgrades < rules.MaxQueued
}

func lowBitrate(row UpgradeRow, rules UpgradeRules) bool {
	return rules.LowBitrateFloorKbps > 0 &&
		(row.SourceFormatID == LowBitrateSourceFormatID ||
			(row.SourceKbps >= 1 && row.SourceKbps < rules.LowBitrateFloorKbps))
}

type UpgradeCandidate struct {
	TrackID ids.TrackId
	UserID  ids.UserId
	Grade   string
}

type UpgradeSelection struct {
	Limit      int
	Generation int
	RetryAfter time.Duration
	MaxQueued  int

	CheckInPlace bool

	LowBitrateFloorKbps int

	Upgradable []TrackStatus
}

type UpgradeAttempt struct {
	RejectedSourceKey string
	CountsAsTry       bool
	Outcome           string
}

type UpgradeHistory struct {
	Tries       int
	Tried       bool
	LastOutcome string
}

func ReadUpgradeHistory(evidence json.RawMessage) (UpgradeHistory, error) {
	object, err := decodeJSONObject(evidence, "upgrade history")
	if err != nil {
		return UpgradeHistory{}, err
	}
	var history UpgradeHistory
	_, history.Tried = object["upgrade_tried_at"]
	if err := readOptionalField(object, "upgrade_tries", &history.Tries); err != nil {
		return UpgradeHistory{}, err
	}
	if err := readOptionalField(object, "upgrade_last_outcome", &history.LastOutcome); err != nil {
		return UpgradeHistory{}, err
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

func (h UpgradeHistory) CooldownReason() string {
	switch {
	case !h.Tried:
		return "none"
	case h.LastOutcome == "no_better_source":
		return "no_better_source"
	case h.LastOutcome == "kept_current" || h.LastOutcome == "failed":
		return "recent_attempt"
	}
	return "other"
}

var UpgradeEvidenceKeys = []string{
	"upgrade_tried_at", "upgrade_tries", "upgrade_last_outcome",
	"best_available_generation", "best_available_reason", "best_available_at",
	"in_place_generation", "in_place_at", "in_place_basis", "in_place_bit_error_rate", "in_place_failures",
}

const MaxRejectedSourceKeys = 25

type UpgradeStateSnapshot struct {
	Evidence           json.RawMessage
	RejectedSourceKeys []string
}

type EvidenceFate int

const (
	KeepEvidence EvidenceFate = iota
	ResetEvidence
)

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

func MergeUpgradeEvidence(trackEvidence, state json.RawMessage) (json.RawMessage, error) {
	merged, err := decodeJSONObject(trackEvidence, "track evidence")
	if err != nil {
		return nil, err
	}
	for _, key := range UpgradeEvidenceKeys {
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

func AppendRejectedSourceKeys(existing, added []string) []string {
	out := append([]string(nil), existing...)
	for _, key := range added {
		if key == "" || containsKey(out, key) {
			continue
		}
		out = append(out, key)
		if len(out) > MaxRejectedSourceKeys {
			out = out[len(out)-MaxRejectedSourceKeys:]
		}
	}
	return out
}

func containsKey(keys []string, key string) bool {
	for _, existing := range keys {
		if existing == key {
			return true
		}
	}
	return false
}

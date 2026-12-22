package core

import (
	"altune/api/shared/ids"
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
	RejectedSourceKey SourceKey
	CountsAsTry       bool
	Outcome           string
}

type UpgradeProgress struct {
	TriedAt                 time.Time
	Tries                   int
	LastOutcome             string
	BestAvailableGeneration int
	BestAvailableReason     string
	BestAvailableAt         time.Time
	InPlaceGeneration       int
	InPlaceAt               time.Time
	InPlaceBasis            string
	InPlaceBitErrorRate     float64
	InPlaceFailures         int
}

func (p UpgradeProgress) History() UpgradeHistory {
	return UpgradeHistory{Tries: p.Tries, Tried: !p.TriedAt.IsZero(), LastOutcome: p.LastOutcome}
}

type UpgradeHistory struct {
	Tries       int
	Tried       bool
	LastOutcome string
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

const MaxRejectedSourceKeys = 25

type UpgradeStateSnapshot struct {
	Progress           UpgradeProgress
	RejectedSourceKeys []SourceKey
}

type EvidenceFate int

const (
	KeepEvidence EvidenceFate = iota
	ResetEvidence
)

type UpgradeSettlement struct {
	RejectedSourceKeys []SourceKey
	Evidence           EvidenceFate
}

func AppendRejectedSourceKeys(existing, added []SourceKey) []SourceKey {
	out := append([]SourceKey(nil), existing...)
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

func containsKey(keys []SourceKey, key SourceKey) bool {
	for _, existing := range keys {
		if existing == key {
			return true
		}
	}
	return false
}

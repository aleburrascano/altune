package core

import (
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"
)

type audioState struct {
	downloadStatus       DownloadStatus
	audioRef             *string
	audioVersion         string
	failureReason        *string
	downloadProvenance   *string
	audioSourceURL       *string
	confidenceScore      *float64
	evidenceJSON         json.RawMessage
	acquisitionStartedAt *time.Time
	acquisitionFence     int
}

func (t *audioState) MarkReady(audioRef string, source ids.Source) error {
	if audioRef == "" {
		return errors.New("audio_ref required for ready status")
	}
	if source == nil {
		return ErrIDSourceRequired
	}
	if t.downloadStatus == AcquisitionReady && t.audioRef != nil && *t.audioRef != audioRef {
		return illegalTransition(EventMarkReady.String(), t.downloadStatus)
	}
	next, err := Transition(t.downloadStatus, EventMarkReady)
	if err != nil {
		return err
	}
	t.setReadyAudio(next, audioRef, source)
	return nil
}

func (t *audioState) ReplaceAudio(audioRef string, source ids.Source) error {
	if audioRef == "" {
		return errors.New("audio_ref required for ready status")
	}
	if source == nil {
		return ErrIDSourceRequired
	}
	next, err := Transition(t.downloadStatus, EventReplaceAudio)
	if err != nil {
		return err
	}
	if !t.IsStreamable() {
		return illegalTransition(EventReplaceAudio.String(), t.downloadStatus)
	}
	t.setReadyAudio(next, audioRef, source)
	return nil
}

func (t *audioState) setReadyAudio(next DownloadStatus, audioRef string, source ids.Source) {
	t.downloadStatus = next
	t.audioRef = &audioRef
	t.audioVersion = source.NewString()
	t.failureReason = nil
	t.acquisitionStartedAt = nil
}

func (t *audioState) SetAudioSource(url string) {
	if url == "" {
		return
	}
	t.audioSourceURL = &url
}

func (t *audioState) SetDownloadProvenance(p DownloadProvenance) {
	if !p.Valid() {
		return
	}
	value := string(p)
	t.downloadProvenance = &value
}

func (t *audioState) SetAcquisitionConfidence(confidence float64, evidence json.RawMessage) error {
	if math.IsNaN(confidence) || confidence < 0 || confidence > 1 {
		return fmt.Errorf("acquisition confidence must be within [0, 1], got %v", confidence)
	}
	if len(evidence) > 0 && !json.Valid(evidence) {
		return errors.New("acquisition evidence must be valid JSON")
	}
	t.confidenceScore = &confidence
	t.evidenceJSON = evidence
	return nil
}

func (t *audioState) AcquisitionConfidence() float64 {
	if t.confidenceScore == nil {
		return 0
	}
	return *t.confidenceScore
}

func (t *audioState) AcquisitionEvidence() json.RawMessage {
	return slices.Clone(t.evidenceJSON)
}

type AcquisitionFailure struct {
	Status               DownloadStatus
	FailureReason        *string
	AudioRef             *string
	AcquisitionStartedAt *time.Time
}

func MarkFailed(from DownloadStatus, reason string) (AcquisitionFailure, error) {
	if reason == "" {
		return AcquisitionFailure{}, errors.New("failure_reason required for failed status")
	}
	next, err := Transition(from, EventMarkFailed)
	if err != nil {
		return AcquisitionFailure{}, err
	}
	return AcquisitionFailure{Status: next, FailureReason: &reason}, nil
}

func FailAcquisition(from DownloadStatus, reason string) (AcquisitionFailure, error) {
	if _, err := Transition(from, EventFailPending); err != nil {
		return AcquisitionFailure{}, err
	}
	return MarkFailed(from, reason)
}

func (t *audioState) apply(failure AcquisitionFailure) {
	t.downloadStatus = failure.Status
	t.failureReason = failure.FailureReason
	t.audioRef = failure.AudioRef
	t.acquisitionStartedAt = failure.AcquisitionStartedAt
}

func (t *audioState) MarkFailed(reason string) error {
	failure, err := MarkFailed(t.downloadStatus, reason)
	if err != nil {
		return err
	}
	t.apply(failure)
	return nil
}

func (t *audioState) FailAcquisition(reason string) error {
	failure, err := FailAcquisition(t.downloadStatus, reason)
	if err != nil {
		return err
	}
	t.apply(failure)
	return nil
}

func (t *audioState) RevertToPending(wallClock clock.Func) error {
	if wallClock == nil {
		return ErrTrackTimestampClockRequired
	}
	next, err := Transition(t.downloadStatus, EventRevertToPending)
	if err != nil {
		return err
	}
	now := wallClock().UTC()
	t.downloadStatus = next
	t.audioRef = nil
	t.failureReason = nil
	t.acquisitionStartedAt = &now
	return nil
}

func (t *audioState) IsStreamable() bool {
	return t.downloadStatus == AcquisitionReady && t.audioRef != nil
}

func (t *audioState) DownloadStatus() DownloadStatus { return t.downloadStatus }

func (t *audioState) AudioRef() *string { return clonePtr(t.audioRef) }

func (t *audioState) AudioVersion() string { return t.audioVersion }

func (t *audioState) FailureReason() *string { return clonePtr(t.failureReason) }

func (t *audioState) DownloadProvenance() *string { return clonePtr(t.downloadProvenance) }

func (t *audioState) AudioSourceURL() *string { return clonePtr(t.audioSourceURL) }

func (t *audioState) ConfidenceScore() *float64 { return clonePtr(t.confidenceScore) }

func (t *audioState) EvidenceJSON() json.RawMessage { return slices.Clone(t.evidenceJSON) }

func (t *audioState) AcquisitionStartedAt() *time.Time { return clonePtr(t.acquisitionStartedAt) }

func (t *audioState) AcquisitionFence() int { return t.acquisitionFence }

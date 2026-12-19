package pipeline

import (
	"altune/api/download/internal/service/matching"
	"altune/api/shared/ids"
	"errors"
	"fmt"
	"time"
)

var ErrInvalidSetting = errors.New("invalid setting")

type number interface {
	~int | ~int64 | ~float64
}

func requirePositive[T number](owner, name string, value T) error {
	if value > 0 {
		return nil
	}
	return fmt.Errorf("%s: %w: %s must be positive, got %v", owner, ErrInvalidSetting, name, value)
}

func requireNotNegative[T number](owner, name string, value T) error {
	if value >= 0 {
		return nil
	}
	return fmt.Errorf("%s: %w: %s must not be negative, got %v", owner, ErrInvalidSetting, name, value)
}

type DownloadSettings struct {
	Cuts             matching.Cuts
	VerifyWidth      int
	CandidateTimeout time.Duration
	ConfidenceFloor  float64
}

func DefaultDownloadSettings() DownloadSettings {
	return DownloadSettings{
		Cuts:             matching.DefaultCuts(),
		VerifyWidth:      ProdVerifyWidth,
		CandidateTimeout: DefaultCandidateTimeout,
		ConfidenceFloor:  matching.DefaultConfidenceFloor,
	}
}

func (s DownloadSettings) validate(owner string) error {
	return errors.Join(
		requirePositive(owner, "VerifyWidth", s.VerifyWidth),
		requirePositive(owner, "CandidateTimeout", s.CandidateTimeout),
		requireNotNegative(owner, "ConfidenceFloor", s.ConfidenceFloor),
	)
}

type StoreSettings struct {
	OwnerID    ids.UserId
	OwnTrackID ids.TrackId
	KeyPrefix  string
}

type AcquireSettings struct {
	ConfidenceFloor       float64
	Timeout               time.Duration
	SupersededAudioGrace  time.Duration
	StoreKeyPrefix        string
	ProvenMaxBitErrorRate float64
	LowBitrateFloorKbps   int
}

func DefaultAcquireSettings() AcquireSettings {
	return AcquireSettings{
		ConfidenceFloor:       matching.DefaultConfidenceFloor,
		Timeout:               AcquireTimeout,
		ProvenMaxBitErrorRate: matching.DefaultCuts().ProvenMax,
	}
}

func (s AcquireSettings) validate(owner string) error {
	return errors.Join(
		requireNotNegative(owner, "ConfidenceFloor", s.ConfidenceFloor),
		requirePositive(owner, "Timeout", s.Timeout),
		requireNotNegative(owner, "SupersededAudioGrace", s.SupersededAudioGrace),
		requireNotNegative(owner, "LowBitrateFloorKbps", s.LowBitrateFloorKbps),
		requireNotNegative(owner, "ProvenMaxBitErrorRate", s.ProvenMaxBitErrorRate),
	)
}

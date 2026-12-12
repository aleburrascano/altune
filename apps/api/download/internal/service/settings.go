package service

import (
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
	Cuts             Cuts
	VerifyWidth      int
	CandidateTimeout time.Duration
	ConfidenceFloor  float64
}

func DefaultDownloadSettings() DownloadSettings {
	return DownloadSettings{
		Cuts:             DefaultCuts(),
		VerifyWidth:      ProdVerifyWidth,
		CandidateTimeout: DefaultCandidateTimeout,
		ConfidenceFloor:  defaultConfidenceFloor,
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
		ConfidenceFloor:       defaultConfidenceFloor,
		Timeout:               AcquireTimeout,
		ProvenMaxBitErrorRate: DefaultCuts().ProvenMax,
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

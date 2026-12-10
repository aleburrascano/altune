package service

import (
	"altune/api/playback/internal/domain"
	"altune/api/shared/ids"
	"fmt"
	"time"
)

type SaveQueueStateInput struct {
	TrackIds       []domain.TrackID
	CurrentIdx     int
	PositionMs     int64
	Shuffled       bool
	RepeatMode     string
	Source         domain.QueueSource
	LegacySourceId domain.SourceID
	NaturalOrder   []domain.TrackID
}

func parseSourceAndRepeat(input SaveQueueStateInput) (domain.SourceID, domain.RepeatMode, error) {
	sourceId, err := domain.FormatQueueSource(input.Source, input.LegacySourceId)
	if err != nil {
		return "", 0, fmt.Errorf("invalid queue source: %w", err)
	}
	rm, err := domain.ParseRepeatMode(input.RepeatMode)
	if err != nil {
		return "", 0, fmt.Errorf("invalid repeat mode: %w", err)
	}
	return sourceId, rm, nil
}

func newQueueState(userId ids.UserId, input SaveQueueStateInput, now time.Time) (*domain.QueueState, error) {
	sourceId, rm, err := parseSourceAndRepeat(input)
	if err != nil {
		return nil, err
	}
	state, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:       userId,
		TrackIds:     input.TrackIds,
		CurrentIdx:   input.CurrentIdx,
		PositionMs:   input.PositionMs,
		Shuffled:     input.Shuffled,
		RepeatMode:   rm,
		SourceId:     sourceId,
		NaturalOrder: input.NaturalOrder,
	}, now)
	if err != nil {
		return nil, fmt.Errorf("invalid queue state: %w", err)
	}
	return state, nil
}

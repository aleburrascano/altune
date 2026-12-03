package domain

import (
	sharedids "altune/go-api/internal/shared/ids"
	"fmt"
	"strings"
	"time"
)

const MaxQueueLength = 10000

const MaxQueueStringBytes = 4096

type TrackID string

type SourceID string

type QueueState struct {
	UserId       sharedids.UserId
	TrackIds     []TrackID
	CurrentIdx   int
	PositionMs   int64
	Shuffled     bool
	RepeatMode   RepeatMode
	SourceId     SourceID
	NaturalOrder []TrackID
	UpdatedAt    time.Time
}

type QueueStateInput struct {
	UserId       sharedids.UserId
	TrackIds     []TrackID
	CurrentIdx   int
	PositionMs   int64
	Shuffled     bool
	RepeatMode   RepeatMode
	SourceId     SourceID
	NaturalOrder []TrackID
}

func newQueueState(in QueueStateInput, updatedAt time.Time) (*QueueState, error) {
	trackIds := emptyIfNil(in.TrackIds)
	naturalOrder := emptyIfNil(in.NaturalOrder)
	if err := checkQueueInvariants(queueInvariantFields{
		PositionMs:   in.PositionMs,
		TrackIds:     trackIds,
		NaturalOrder: naturalOrder,
		SourceId:     in.SourceId,
		CurrentIdx:   in.CurrentIdx,
	}); err != nil {
		return nil, err
	}
	currentIdx, _ := indexWithinQueue(in.CurrentIdx, len(trackIds))
	return &QueueState{
		UserId:       in.UserId,
		TrackIds:     trackIds,
		CurrentIdx:   currentIdx,
		PositionMs:   in.PositionMs,
		Shuffled:     in.Shuffled,
		RepeatMode:   in.RepeatMode,
		SourceId:     in.SourceId,
		NaturalOrder: naturalOrder,
		UpdatedAt:    updatedAt,
	}, nil
}

func (q *QueueState) Validate() error {
	if err := checkQueueInvariants(queueInvariantFields{
		PositionMs:   q.PositionMs,
		TrackIds:     q.TrackIds,
		NaturalOrder: q.NaturalOrder,
		SourceId:     q.SourceId,
		CurrentIdx:   q.CurrentIdx,
	}); err != nil {
		return err
	}
	return q.currentTrackIdPresent()
}

func (q *QueueState) currentTrackIdPresent() error {
	if id, hasCurrent := q.CurrentTrackId(); hasCurrent && id == "" {
		return newValidationError(KindCurrentTrackIdMissing, "trackIds[currentIdx] must be a non-empty track id")
	}
	return nil
}

type queueInvariantFields struct {
	PositionMs   int64
	TrackIds     []TrackID
	NaturalOrder []TrackID
	SourceId     SourceID
	CurrentIdx   int
}

func checkQueueInvariants(fields queueInvariantFields) error {
	if fields.PositionMs < 0 {
		return newValidationError(KindPositionMsNegative, fmt.Sprintf("positionMs must be non-negative, got %d", fields.PositionMs))
	}
	if err := lengthWithinBound("trackIds", len(fields.TrackIds)); err != nil {
		return err
	}
	if err := lengthWithinBound("naturalOrder", len(fields.NaturalOrder)); err != nil {
		return err
	}
	if err := elementsStorable("trackIds", fields.TrackIds); err != nil {
		return err
	}
	if err := elementsStorable("naturalOrder", fields.NaturalOrder); err != nil {
		return err
	}
	if err := stringStorable("sourceId", string(fields.SourceId)); err != nil {
		return err
	}
	if _, err := indexWithinQueue(fields.CurrentIdx, len(fields.TrackIds)); err != nil {
		return err
	}
	return nil
}

func emptyIfNil(values []TrackID) []TrackID {
	if values == nil {
		return []TrackID{}
	}
	return values
}

func elementsStorable(field string, values []TrackID) error {
	for _, value := range values {
		if err := stringStorable(field, string(value)); err != nil {
			return err
		}
	}
	return nil
}

func stringStorable(field, value string) error {
	if len(value) > MaxQueueStringBytes {
		return newValidationError(KindStringTooLong, fmt.Sprintf("%s length %d bytes exceeds maximum %d", field, len(value), MaxQueueStringBytes))
	}
	if strings.IndexByte(value, 0) >= 0 {
		return newValidationError(KindStringContainsNul, fmt.Sprintf("%s contains a NUL byte, which cannot be stored", field))
	}
	return nil
}

func lengthWithinBound(field string, length int) error {
	if length > MaxQueueLength {
		return newValidationError(KindQueueTooLong, fmt.Sprintf("%s length %d exceeds maximum %d", field, length, MaxQueueLength))
	}
	return nil
}

func (q *QueueState) CurrentTrackId() (TrackID, bool) {
	if !indexInBounds(q.CurrentIdx, len(q.TrackIds)) {
		return "", false
	}
	return q.TrackIds[q.CurrentIdx], true
}

func indexInBounds(idx, queueLen int) bool {
	return idx >= 0 && idx < queueLen
}

func indexWithinQueue(currentIdx, queueLen int) (int, error) {
	if queueLen == 0 {
		return 0, nil
	}
	if !indexInBounds(currentIdx, queueLen) {
		return 0, newValidationError(KindCurrentIdxOutOfRange, fmt.Sprintf("currentIdx %d out of range [0, %d)", currentIdx, queueLen))
	}
	return currentIdx, nil
}

func NewQueueState(in QueueStateInput, now time.Time) (*QueueState, error) {
	state, err := newQueueState(in, now)
	if err != nil {
		return nil, err
	}
	if err := state.currentTrackIdPresent(); err != nil {
		return nil, err
	}
	if err := state.canonicalizeTrackIds(); err != nil {
		return nil, err
	}
	return state, nil
}

func (q *QueueState) canonicalizeTrackIds() error {
	trackIds, err := canonicalTrackIds("trackIds", q.TrackIds)
	if err != nil {
		return err
	}
	naturalOrder, err := canonicalTrackIds("naturalOrder", q.NaturalOrder)
	if err != nil {
		return err
	}
	var permuteErr error
	if len(naturalOrder) > 0 || q.Shuffled {
		permuteErr = naturalOrderPermutes(trackIds, naturalOrder)
	}
	if permuteErr != nil {
		return permuteErr
	}
	q.TrackIds = trackIds
	q.NaturalOrder = naturalOrder
	return nil
}

func canonicalTrackIds(field string, ids []TrackID) ([]TrackID, error) {
	canonical := make([]TrackID, len(ids))
	for i, id := range ids {
		parsed, err := canonicalTrackId(fmt.Sprintf("%s[%d]", field, i), id)
		if err != nil {
			return nil, err
		}
		canonical[i] = parsed
	}
	return canonical, nil
}

func canonicalTrackId(field string, id TrackID) (TrackID, error) {
	parsed, err := sharedids.ParseEntityId(string(id))
	if err != nil {
		return "", newValidationError(KindMalformedTrackId, field+" is not a track id")
	}
	return TrackID(parsed.String()), nil
}

func naturalOrderPermutes(trackIds, naturalOrder []TrackID) error {
	if !sameTracks(trackIds, naturalOrder) {
		return newValidationError(KindNaturalOrderMismatch, "naturalOrder must hold exactly the tracks in trackIds")
	}
	return nil
}

func sameTracks(a, b []TrackID) bool {
	if len(a) != len(b) {
		return false
	}
	remaining := make(map[TrackID]int, len(a))
	for _, id := range a {
		remaining[id]++
	}
	for _, id := range b {
		if remaining[id] == 0 {
			return false
		}
		remaining[id]--
	}
	return true
}

func RehydrateQueueState(in QueueStateInput, updatedAt time.Time) (*QueueState, error) {
	return newQueueState(in, updatedAt)
}

func EmptyQueueState(userId sharedids.UserId, now time.Time) *QueueState {
	state, err := newQueueState(QueueStateInput{UserId: userId}, now)
	if err != nil {
		panic("empty queue state must always be valid: " + err.Error())
	}
	return state
}

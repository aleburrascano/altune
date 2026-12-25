package catalog

import "time"

const (
	PacketsPerRun       = 24
	FailuresBeforeAlert = 24
	BehindAfter         = 24 * time.Hour
)

type Sequence int64

func NewSequence(n int64) (Sequence, error) {
	return 0, nil
}

type Origin struct {
	Schema      Sequence
	Replication Sequence
	SourceAt    time.Time
}

type State struct {
	Loaded    bool
	Origin    Origin
	AppliedAt time.Time
}

type Op int

const (
	OpInsert Op = iota + 1
	OpUpdate
	OpDelete
)

func ParseOp(text string) (Op, error) {
	return 0, nil
}

type Change struct {
	Seq         int64
	Transaction int64
	Table       string
	Op          Op
	Old         Fields
	New         Fields
}

type Packet struct {
	Origin  Origin
	Changes []Change
}

type WriteKind int

const (
	WriteDelete WriteKind = iota + 1
	WriteUpsert
)

type Write struct {
	Kind  WriteKind
	Table string
	Key   []Cell
	Row   KeptRow
}

type Applied struct {
	Origin Origin
	Writes []Write
}

func WritesOf(changes []Change) ([]Write, error) {
	return nil, nil
}

type Step struct {
	Fetch  bool
	Packet Sequence
	Reason error
}

func FeedNext(state State, stopped error) Step {
	return Step{}
}

func Check(state State, packet Packet) error {
	return nil
}

type Status int

const (
	StatusCurrent Status = iota + 1
	StatusBehind
)

func StatusOf(state State, now time.Time) Status {
	return 0
}

package catalog

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"
)

const (
	PacketsPerRun       = 24
	FailuresBeforeAlert = 24
	BehindAfter         = 24 * time.Hour
)

type Sequence int64

func NewSequence(n int64) (Sequence, error) {
	if n <= 0 {
		return 0, fmt.Errorf("%w: %d", ErrBadSequence, n)
	}
	return Sequence(n), nil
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
	switch text {
	case "i":
		return OpInsert, nil
	case "u":
		return OpUpdate, nil
	case "d":
		return OpDelete, nil
	}
	return 0, fmt.Errorf("%w: %q", ErrBadOp, text)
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
	var writes []Write
	for _, change := range inApplyOrder(changes) {
		table, ok := TableNamed(change.Table)
		if !ok {
			continue
		}
		made, err := writesOf(table, change)
		if err != nil {
			return nil, fmt.Errorf("change %d: %w", change.Seq, err)
		}
		writes = append(writes, made...)
	}
	return writes, nil
}

func inApplyOrder(changes []Change) []Change {
	last := map[int64]int64{}
	for _, c := range changes {
		last[c.Transaction] = max(last[c.Transaction], c.Seq)
	}
	ordered := slices.Clone(changes)
	slices.SortStableFunc(ordered, func(a, b Change) int {
		return cmp.Or(cmp.Compare(last[a.Transaction], last[b.Transaction]), cmp.Compare(a.Transaction, b.Transaction), cmp.Compare(a.Seq, b.Seq))
	})
	return ordered
}

func writesOf(table Table, change Change) ([]Write, error) {
	switch change.Op {
	case OpInsert:
		return upsertOf(table, change.New)
	case OpDelete:
		return deleteOf(table, change.Old)
	case OpUpdate:
		deleted, err := deleteOf(table, change.Old)
		if err != nil {
			return nil, err
		}
		merged := maps.Clone(change.Old)
		maps.Copy(merged, change.New)
		upserted, err := upsertOf(table, merged)
		if err != nil {
			return nil, err
		}
		return append(deleted, upserted...), nil
	}
	return nil, fmt.Errorf("%w: %d", ErrBadOp, change.Op)
}

func upsertOf(table Table, row Fields) ([]Write, error) {
	kept, keep, err := Keep(table, row)
	if err != nil || !keep {
		return nil, err
	}
	key, err := KeyOf(table, row)
	if err != nil {
		return nil, err
	}
	return []Write{{Kind: WriteUpsert, Table: table.Name, Key: key, Row: kept}}, nil
}

func deleteOf(table Table, row Fields) ([]Write, error) {
	key, err := KeyOf(table, row)
	if err != nil {
		return nil, err
	}
	return []Write{{Kind: WriteDelete, Table: table.Name, Key: key}}, nil
}

type Step struct {
	Fetch  bool
	Packet Sequence
	Reason error
}

func FeedNext(state State, stopped error) Step {
	switch {
	case stopped != nil:
		return Step{Reason: stopped}
	case !state.Loaded:
		return Step{Reason: ErrNotLoaded}
	}
	return Step{Fetch: true, Packet: state.Origin.Replication + 1}
}

func Check(state State, packet Packet) error {
	switch {
	case !state.Loaded:
		return ErrNotLoaded
	case packet.Origin.Schema != state.Origin.Schema:
		return fmt.Errorf("%w: packet schema %d, mirror schema %d", ErrSchemaChanged, packet.Origin.Schema, state.Origin.Schema)
	case packet.Origin.Replication != state.Origin.Replication+1:
		return fmt.Errorf("%w: packet %d after mirror %d", ErrOutOfOrder, packet.Origin.Replication, state.Origin.Replication)
	}
	return nil
}

type Status int

const (
	StatusCurrent Status = iota + 1
	StatusBehind
)

func StatusOf(state State, now time.Time) Status {
	if !state.Loaded || now.Sub(state.Origin.SourceAt) >= BehindAfter {
		return StatusBehind
	}
	return StatusCurrent
}

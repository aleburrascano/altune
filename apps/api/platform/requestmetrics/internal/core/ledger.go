package core

import (
	"maps"
	"slices"
	"strings"
	"time"
)

const (
	maxRoutes        = 256
	maxReasons       = 32
	maxStatusReasons = 16
	maxBatchRows     = 10000
	maxHourRows      = maxRoutes + 2
	MaxHours         = maxBatchRows / maxHourRows
	otherReason      = "other"
)

func AdmitsAnotherRoute(routes int) bool {
	return routes < maxRoutes
}

type reason string

func (r reason) fromStatus() bool {
	_, ok := parseStatusReason(string(r))
	return ok
}

type cell struct {
	count   [NumStatusClasses]uint64
	sumMs   uint64
	buckets [numBuckets]uint64
	reasons map[reason]uint64
}

func newCell() *cell {
	return &cell{reasons: map[reason]uint64{}}
}

type hourCells map[rowKey]*cell

type Ledger struct {
	hours   map[time.Time]hourCells
	dropped Dropped
}

func NewLedger() *Ledger {
	return &Ledger{hours: map[time.Time]hourCells{}}
}

func (l *Ledger) cellsOf(hour time.Time) (hourCells, bool) {
	if cells, ok := l.hours[hour]; ok {
		return cells, true
	}
	if !l.roomFor(hour) {
		return nil, false
	}
	cells := hourCells{}
	l.hours[hour] = cells
	return cells, true
}

func (l *Ledger) roomFor(hour time.Time) bool {
	if len(l.hours) < MaxHours {
		return true
	}
	oldest := slices.MinFunc(slices.Collect(maps.Keys(l.hours)), time.Time.Compare)
	if hour.Before(oldest) {
		return false
	}
	l.drop(oldest, len(l.hours[oldest]))
	delete(l.hours, oldest)
	return true
}

func (l *Ledger) drop(hour time.Time, rows int) {
	if l.dropped.Rows == 0 || hour.Before(l.dropped.First) {
		l.dropped.First = hour
	}
	if l.dropped.Rows == 0 || hour.After(l.dropped.Last) {
		l.dropped.Last = hour
	}
	l.dropped.Rows += rows
}

func (l *Ledger) Add(req Request, hour time.Time) {
	cells, kept := l.cellsOf(hour)
	if !kept {
		l.drop(hour, rowsOf(req))
		return
	}
	cells.cell(rowOf(req.method, req.route)).record(req)
	if req.carriedToken {
		cells.cell(authenticatedRow()).record(req)
	}
}

func rowsOf(req Request) int {
	if req.carriedToken {
		return 2
	}
	return 1
}

func (h hourCells) cell(row rowKey) *cell {
	if _, ok := h[row]; !ok && (!AdmitsAnotherRoute(h.routeRows()) || row.nameLen() > maxRowNameLen) && row != authenticatedRow() {
		row = overflowRow()
	}
	if c, ok := h[row]; ok {
		return c
	}
	c := newCell()
	h[row] = c
	return c
}

func (h hourCells) routeRows() int {
	rows := len(h)
	for _, special := range []rowKey{authenticatedRow(), overflowRow()} {
		if _, ok := h[special]; ok {
			rows--
		}
	}
	return rows
}

func (c *cell) record(req Request) {
	if class := req.Class(); class != NoClass {
		c.count[class]++
	}
	c.sumMs += uint64(req.LatencyMs())
	c.buckets[req.bucket]++
	if req.reason != "" {
		c.addReason(req.reason, 1)
	}
}

func (c *cell) addReason(key reason, n uint64) {
	c.reasons[c.admit(key)] += n
}

func (c *cell) admit(key reason) reason {
	if _, known := c.reasons[key]; known || key == otherReason {
		return key
	}
	named, statuses := c.namedReasons()
	if named >= maxReasons || key.fromStatus() && statuses >= maxStatusReasons {
		return otherReason
	}
	return key
}

func (c *cell) namedReasons() (named, statuses int) {
	for key := range c.reasons {
		if key == otherReason {
			continue
		}
		named++
		if key.fromStatus() {
			statuses++
		}
	}
	return named, statuses
}

func (c *cell) delta(hour time.Time, row RowName) OutcomeDelta {
	d := OutcomeDelta{
		Hour: hour, Row: row, Count2xx: c.count[Class2xx], Count4xx: c.count[Class4xx], Count5xx: c.count[Class5xx],
		SumMs: c.sumMs, Buckets: map[string]uint64{}, Reasons: map[string]uint64{},
	}
	for i, n := range c.buckets {
		if n > 0 {
			d.Buckets[BucketLabel(i)] = n
		}
	}
	for key, n := range c.reasons {
		d.Reasons[string(key)] = n
	}
	return d
}

type Dropped struct {
	Rows  int
	First time.Time
	Last  time.Time
}

type Batch struct {
	hours   map[time.Time]hourCells
	dropped Dropped
}

func (l *Ledger) Drain() Batch {
	drained := Batch{hours: l.hours, dropped: l.dropped}
	l.hours, l.dropped = map[time.Time]hourCells{}, Dropped{}
	return drained
}

func (b Batch) Dropped() Dropped {
	return b.dropped
}

func (b Batch) Deltas() []OutcomeDelta {
	var out []OutcomeDelta
	for hour, cells := range b.hours {
		for row, c := range cells {
			out = append(out, c.delta(hour, row.name()))
		}
	}
	slices.SortFunc(out, func(a, b OutcomeDelta) int {
		if byHour := a.Hour.Compare(b.Hour); byHour != 0 {
			return byHour
		}
		return strings.Compare(string(a.Row), string(b.Row))
	})
	return out
}

func (l *Ledger) Restore(b Batch) {
	for _, hour := range slices.SortedFunc(maps.Keys(b.hours), time.Time.Compare) {
		cells := b.hours[hour]
		into, kept := l.cellsOf(hour)
		if !kept {
			l.drop(hour, len(cells))
			continue
		}
		for _, row := range slices.SortedFunc(maps.Keys(cells), byRowName) {
			into.cell(row).merge(cells[row])
		}
	}
}

func byRowName(a, b rowKey) int {
	return strings.Compare(string(a.name()), string(b.name()))
}

func (c *cell) merge(from *cell) {
	for class, n := range from.count {
		c.count[class] += n
	}
	c.sumMs += from.sumMs
	for i, n := range from.buckets {
		c.buckets[i] += n
	}
	for key, n := range from.reasons {
		c.addReason(key, n)
	}
}

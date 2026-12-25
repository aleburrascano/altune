package core

import (
	"maps"
	"slices"
	"strings"
)

const (
	maxRoutes        = 256
	maxReasons       = 32
	maxStatusReasons = 16
	maxBatchRows     = 10000
	maxHourRows      = maxRoutes + 2
	MaxHours         = maxBatchRows / maxHourRows
)

func AdmitsAnotherRoute(routes int) bool {
	return routes < maxRoutes
}

type reason struct {
	name     string
	ofStatus bool
}

var otherReason = reason{name: overflowReasonName}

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

type hourRow struct {
	hour Hour
	row  rowKey
}

type Ledger struct {
	hours       map[Hour]hourCells
	dropped     Dropped
	droppedRows map[hourRow]bool
}

func NewLedger() *Ledger {
	return &Ledger{hours: map[Hour]hourCells{}, droppedRows: map[hourRow]bool{}}
}

func (l *Ledger) cellsOf(hour Hour) (hourCells, bool) {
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

func (l *Ledger) roomFor(hour Hour) bool {
	if len(l.hours) < MaxHours {
		return true
	}
	oldest := slices.MinFunc(slices.Collect(maps.Keys(l.hours)), Hour.Compare)
	if hour.Compare(oldest) < 0 {
		return false
	}
	l.drop(oldest, slices.Collect(maps.Keys(l.hours[oldest])))
	delete(l.hours, oldest)
	return true
}

func (l *Ledger) drop(hour Hour, rows []rowKey) {
	fresh := 0
	for _, row := range rows {
		if key := (hourRow{hour: hour, row: row}); !l.droppedRows[key] {
			l.droppedRows[key] = true
			fresh++
		}
	}
	if fresh == 0 {
		return
	}
	if l.dropped.Rows == 0 || hour.Compare(l.dropped.First) < 0 {
		l.dropped.First = hour
	}
	if l.dropped.Rows == 0 || hour.Compare(l.dropped.Last) > 0 {
		l.dropped.Last = hour
	}
	l.dropped.Rows += fresh
}

func (l *Ledger) Add(req Request, hour Hour) {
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

func rowsOf(req Request) []rowKey {
	if req.carriedToken {
		return []rowKey{rowOf(req.method, req.route), authenticatedRow()}
	}
	return []rowKey{rowOf(req.method, req.route)}
}

func (h hourCells) cell(row rowKey) *cell {
	if _, ok := h[row]; !ok && (!AdmitsAnotherRoute(h.routeRows()) || row.nameChars() > MaxRowNameChars) && row != authenticatedRow() {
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
	if req.reason != (reason{}) {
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
	if named >= maxReasons || key.ofStatus && statuses >= maxStatusReasons {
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
		if key.ofStatus {
			statuses++
		}
	}
	return named, statuses
}

func (c *cell) delta(hour Hour, row RowName) OutcomeDelta {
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
		d.Reasons[key.name] = n
	}
	return d
}

type Dropped struct {
	Rows  int
	First Hour
	Last  Hour
}

type Batch struct {
	hours   map[Hour]hourCells
	dropped Dropped
}

func (l *Ledger) Drain() Batch {
	drained := Batch{hours: l.hours, dropped: l.dropped}
	l.hours, l.dropped, l.droppedRows = map[Hour]hourCells{}, Dropped{}, map[hourRow]bool{}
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
	return out
}

func (l *Ledger) Restore(b Batch) {
	for _, hour := range slices.SortedFunc(maps.Keys(b.hours), Hour.Compare) {
		cells := b.hours[hour]
		into, kept := l.cellsOf(hour)
		if !kept {
			l.drop(hour, slices.Collect(maps.Keys(cells)))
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
	for _, key := range slices.SortedFunc(maps.Keys(from.reasons), byReasonName) {
		c.addReason(key, from.reasons[key])
	}
}

func byReasonName(a, b reason) int {
	return strings.Compare(a.name, b.name)
}

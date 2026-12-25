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

type hourRows map[rowKey]bool

type Ledger struct {
	hours   map[Hour]hourCells
	dropped map[Hour]hourRows
}

func NewLedger() *Ledger {
	return &Ledger{hours: map[Hour]hourCells{}, dropped: map[Hour]hourRows{}}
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
	lost, ok := l.dropped[hour]
	if !ok {
		lost = hourRows{}
		l.dropped[hour] = lost
	}
	for _, row := range rows {
		lost[foldRow(row, lost.holds, lost.routeRows())] = true
	}
}

func (h hourRows) holds(row rowKey) bool {
	return h[row]
}

func (h hourRows) routeRows() int {
	return routeRowsOf(len(h), h.holds)
}

func foldRow(row rowKey, holds func(rowKey) bool, routeRows int) rowKey {
	if holds(row) || row == authenticatedRow() {
		return row
	}
	if !AdmitsAnotherRoute(routeRows) || row.nameChars() > MaxRowNameChars {
		return overflowRow()
	}
	return row
}

func routeRowsOf(rows int, holds func(rowKey) bool) int {
	for _, special := range []rowKey{authenticatedRow(), overflowRow()} {
		if holds(special) {
			rows--
		}
	}
	return rows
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
	row = foldRow(row, h.holds, h.routeRows())
	if c, ok := h[row]; ok {
		return c
	}
	c := newCell()
	h[row] = c
	return c
}

func (h hourCells) holds(row rowKey) bool {
	_, ok := h[row]
	return ok
}

func (h hourCells) routeRows() int {
	return routeRowsOf(len(h), h.holds)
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
	drained := Batch{hours: l.hours, dropped: droppedOf(l.dropped)}
	l.hours, l.dropped = map[Hour]hourCells{}, map[Hour]hourRows{}
	return drained
}

func droppedOf(lost map[Hour]hourRows) Dropped {
	var d Dropped
	for hour, rows := range lost {
		if len(rows) == 0 {
			continue
		}
		if d.Rows == 0 || hour.Compare(d.First) < 0 {
			d.First = hour
		}
		if d.Rows == 0 || hour.Compare(d.Last) > 0 {
			d.Last = hour
		}
		d.Rows += len(rows)
	}
	return d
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

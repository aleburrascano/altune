package core

import (
	"maps"
	"slices"
	"strings"
	"time"
)

const (
	MaxRoutes        = 256
	MaxReasons       = 32
	MaxStatusReasons = 16
	MaxBatchRows     = 10000
	OtherReason      = "other"
)

type reasonKey struct {
	reason string
	status int
}

type cell struct {
	count    [NumStatusClasses]uint64
	sumMs    uint64
	buckets  [NumBuckets]uint64
	reasons  map[reasonKey]uint64
	named    int
	statuses int
}

func newCell() *cell {
	return &cell{reasons: map[reasonKey]uint64{}}
}

type hourCells map[Row]*cell

type Ledger struct {
	hours map[time.Time]hourCells
}

func NewLedger() *Ledger {
	return &Ledger{hours: map[time.Time]hourCells{}}
}

func (l *Ledger) cellsOf(hour time.Time) hourCells {
	cells, ok := l.hours[hour]
	if !ok {
		cells = hourCells{}
		l.hours[hour] = cells
	}
	return cells
}

func (l *Ledger) Add(req Request, hour time.Time) {
	cells := l.cellsOf(hour)
	cells.cell(RowOf(req.Method(), req.Route())).record(req)
	if req.Authenticated() {
		cells.cell(AuthenticatedRow()).record(req)
	}
}

func (h hourCells) cell(row Row) *cell {
	if _, ok := h[row]; !ok && (h.routeRows() >= MaxRoutes || row.NameLen() > MaxRowNameLen) && row != AuthenticatedRow() {
		row = OverflowRow()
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
	for _, special := range []Row{AuthenticatedRow(), OverflowRow()} {
		if _, ok := h[special]; ok {
			rows--
		}
	}
	return rows
}

func (c *cell) record(req Request) {
	if class := ClassOf(req.Status()); class != NoClass {
		c.count[class]++
	}
	c.sumMs += uint64(req.LatencyMs())
	c.buckets[BucketIndex(req.LatencyMs())]++
	if key, failed := failureOf(req); failed {
		c.addReason(key, 1)
	}
}

func failureOf(req Request) (reasonKey, bool) {
	if req.RejectReason() != "" {
		return reasonKey{reason: req.RejectReason()}, true
	}
	if req.Status() >= firstRejectedStatus {
		return reasonKey{status: req.Status()}, true
	}
	return reasonKey{}, false
}

func (c *cell) addReason(key reasonKey, n uint64) {
	c.reasons[c.admit(key)] += n
}

func (c *cell) admit(key reasonKey) reasonKey {
	other := reasonKey{reason: OtherReason}
	if _, known := c.reasons[key]; known || key == other {
		return key
	}
	isStatus := key.reason == ""
	if c.named >= MaxReasons || isStatus && c.statuses >= MaxStatusReasons {
		return other
	}
	c.named++
	if isStatus {
		c.statuses++
	}
	return key
}

func (k reasonKey) name() string {
	if k.reason != "" {
		return k.reason
	}
	return StatusReason(k.status)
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
		d.Reasons[key.name()] += n
	}
	return d
}

type Batch struct {
	hours map[time.Time]hourCells
}

func (l *Ledger) Take() Batch {
	return Batch{hours: l.takeOldestHours(MaxBatchRows)}
}

func (b Batch) Deltas() []OutcomeDelta {
	var out []OutcomeDelta
	for hour, cells := range b.hours {
		for row, c := range cells {
			out = append(out, c.delta(hour, row.Name()))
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

func (l *Ledger) takeOldestHours(limit int) map[time.Time]hourCells {
	taken := map[time.Time]hourCells{}
	rows := 0
	for _, hour := range slices.SortedFunc(maps.Keys(l.hours), time.Time.Compare) {
		cells := l.hours[hour]
		if rows > 0 && rows+len(cells) > limit {
			break
		}
		taken[hour] = cells
		rows += len(cells)
		delete(l.hours, hour)
	}
	return taken
}

func (l *Ledger) Restore(deltas []OutcomeDelta) {
	for _, d := range deltas {
		l.cellsOf(d.Hour).cell(RowNamed(d.Row)).restore(d)
	}
}

func reasonKeyOf(name string) reasonKey {
	if status, ok := ParseStatusReason(name); ok {
		return reasonKey{status: status}
	}
	return reasonKey{reason: name}
}

func (c *cell) restore(d OutcomeDelta) {
	c.count[Class2xx] += d.Count2xx
	c.count[Class4xx] += d.Count4xx
	c.count[Class5xx] += d.Count5xx
	c.sumMs += d.SumMs
	for label, n := range d.Buckets {
		c.buckets[BucketOfLabel(label)] += n
	}
	for name, n := range d.Reasons {
		c.addReason(reasonKeyOf(name), n)
	}
}

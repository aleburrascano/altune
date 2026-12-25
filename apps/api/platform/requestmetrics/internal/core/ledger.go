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

func AdmitsAnotherRoute(routes int) bool {
	return routes < MaxRoutes
}

type reason string

func (r reason) fromStatus() bool {
	_, ok := ParseStatusReason(string(r))
	return ok
}

type cell struct {
	count   [NumStatusClasses]uint64
	sumMs   uint64
	buckets [NumBuckets]uint64
	reasons map[reason]uint64
}

func newCell() *cell {
	return &cell{reasons: map[reason]uint64{}}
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
	if req.CarriedToken() {
		cells.cell(AuthenticatedRow()).record(req)
	}
}

func (h hourCells) cell(row Row) *cell {
	if _, ok := h[row]; !ok && (!AdmitsAnotherRoute(h.routeRows()) || row.NameLen() > MaxRowNameLen) && row != AuthenticatedRow() {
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
	if class := req.Class(); class != NoClass {
		c.count[class]++
	}
	c.sumMs += uint64(req.LatencyMs())
	c.buckets[req.Bucket()]++
	if req.reason != "" {
		c.addReason(req.reason, 1)
	}
}

func (c *cell) addReason(key reason, n uint64) {
	c.reasons[c.admit(key)] += n
}

func (c *cell) admit(key reason) reason {
	if _, known := c.reasons[key]; known || key == OtherReason {
		return key
	}
	named, statuses := c.namedReasons()
	if named >= MaxReasons || key.fromStatus() && statuses >= MaxStatusReasons {
		return OtherReason
	}
	return key
}

func (c *cell) namedReasons() (named, statuses int) {
	for key := range c.reasons {
		if key == OtherReason {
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

func (c *cell) restore(d OutcomeDelta) {
	c.count[Class2xx] += d.Count2xx
	c.count[Class4xx] += d.Count4xx
	c.count[Class5xx] += d.Count5xx
	c.sumMs += d.SumMs
	for label, n := range d.Buckets {
		c.buckets[BucketOfLabel(label)] += n
	}
	for name, n := range d.Reasons {
		c.addReason(reason(name), n)
	}
}

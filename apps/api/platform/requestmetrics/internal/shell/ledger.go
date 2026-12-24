package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	otherReason      = "other"
	maxStatusReasons = 16
	maxReasons       = 32
	errorFloor       = 400
	maxBatchRows     = 10000
)

type reasonKey struct {
	reason string
	status int
}

type cell struct {
	count    [numStatusClasses]uint64
	sumMs    uint64
	buckets  []uint64
	reasons  map[reasonKey]uint64
	named    int
	statuses int
}

func newCell() *cell {
	return &cell{buckets: make([]uint64, len(bucketUpperBoundsMs)+1), reasons: map[reasonKey]uint64{}}
}

type hourCells map[core.Row]*cell

type ledger struct {
	mu    sync.Mutex
	hours map[time.Time]hourCells
}

func newLedger() *ledger {
	return &ledger{hours: map[time.Time]hourCells{}}
}

func (l *ledger) cellsOf(hour time.Time) hourCells {
	cells, ok := l.hours[hour]
	if !ok {
		cells = hourCells{}
		l.hours[hour] = cells
	}
	return cells
}

func (l *ledger) add(req core.Request, hour time.Time, class int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cells := l.cellsOf(hour)
	cells.cell(core.RowOf(req.Method(), req.Route())).record(class, req)
	if req.Authenticated() {
		cells.cell(core.AuthenticatedRow()).record(class, req)
	}
}

func (h hourCells) cell(row core.Row) *cell {
	if _, ok := h[row]; !ok && (h.routeRows() >= maxRoutes || row.NameLen() > core.MaxRowNameLen) && row != core.AuthenticatedRow() {
		row = core.OverflowRow()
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
	for _, special := range []core.Row{core.AuthenticatedRow(), core.OverflowRow()} {
		if _, ok := h[special]; ok {
			rows--
		}
	}
	return rows
}

func (c *cell) record(class int, req core.Request) {
	if class >= 0 {
		c.count[class]++
	}
	c.sumMs += uint64(req.LatencyMs())
	c.buckets[bucketIndex(req.LatencyMs())]++
	if req.RejectReason() == "" && req.Status() < errorFloor {
		return
	}
	key := reasonKey{reason: req.RejectReason()}
	if key.reason == "" {
		key.status = req.Status()
	}
	c.addReason(key, 1)
}

func (c *cell) addReason(key reasonKey, n uint64) {
	c.reasons[c.admit(key)] += n
}

func (c *cell) admit(key reasonKey) reasonKey {
	other := reasonKey{reason: otherReason}
	if _, known := c.reasons[key]; known || key == other {
		return key
	}
	isStatus := key.reason == ""
	if c.named >= maxReasons || isStatus && c.statuses >= maxStatusReasons {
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
	return core.StatusReason(k.status)
}

func (c *cell) delta(hour time.Time, row core.RowName) core.OutcomeDelta {
	d := core.OutcomeDelta{
		Hour: hour, Row: row, Count2xx: c.count[class2xx], Count4xx: c.count[class4xx], Count5xx: c.count[class5xx],
		SumMs: c.sumMs, Buckets: map[string]uint64{}, Reasons: map[string]uint64{},
	}
	for i, n := range c.buckets {
		if n > 0 {
			d.Buckets[bucketLabel(i)] = n
		}
	}
	for key, n := range c.reasons {
		d.Reasons[key.name()] += n
	}
	return d
}

func (l *ledger) drain() []core.OutcomeDelta {
	l.mu.Lock()
	hours := l.takeOldestHours(maxBatchRows)
	l.mu.Unlock()
	var out []core.OutcomeDelta
	for hour, cells := range hours {
		for row, c := range cells {
			out = append(out, c.delta(hour, row.Name()))
		}
	}
	slices.SortFunc(out, func(a, b core.OutcomeDelta) int {
		if byHour := a.Hour.Compare(b.Hour); byHour != 0 {
			return byHour
		}
		return strings.Compare(string(a.Row), string(b.Row))
	})
	return out
}

func (l *ledger) takeOldestHours(limit int) map[time.Time]hourCells {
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

func (l *ledger) restore(deltas []core.OutcomeDelta) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, d := range deltas {
		l.cellsOf(d.Hour).cell(core.RowNamed(d.Row)).restore(d)
	}
}

func reasonKeyOf(name string) reasonKey {
	if status, ok := core.ParseStatusReason(name); ok {
		return reasonKey{status: status}
	}
	return reasonKey{reason: name}
}

func (c *cell) restore(d core.OutcomeDelta) {
	c.count[class2xx] += d.Count2xx
	c.count[class4xx] += d.Count4xx
	c.count[class5xx] += d.Count5xx
	c.sumMs += d.SumMs
	for label, n := range d.Buckets {
		c.buckets[bucketOfLabel(label)] += n
	}
	for name, n := range d.Reasons {
		c.addReason(reasonKeyOf(name), n)
	}
}

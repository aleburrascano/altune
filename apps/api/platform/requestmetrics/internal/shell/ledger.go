package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	authenticatedRoute = "any authenticated"
	overflowOutcome    = "overflow"
	otherReason        = "other"
	maxOutcomeKeys     = 256
	maxStatusReasons   = 16
	maxReasons         = 32
	failureFloor       = 400
	maxBatchRows       = 10000
)

type cellKey struct {
	method string
	route  string
}

func authenticatedKey() cellKey {
	return cellKey{route: authenticatedRoute}
}

func overflowKey() cellKey {
	return cellKey{route: overflowOutcome}
}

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

type hourCells map[cellKey]*cell

type ledger struct {
	mu    sync.Mutex
	hours map[time.Time]hourCells
}

func newLedger() *ledger {
	return &ledger{hours: map[time.Time]hourCells{}}
}

func bucketIndex(ms int64) int {
	return sort.Search(len(bucketUpperBoundsMs), func(i int) bool { return ms <= bucketUpperBoundsMs[i] })
}

func bucketOfLabel(label string) int {
	for i := range bucketUpperBoundsMs {
		if bucketLabel(i) == label {
			return i
		}
	}
	return len(bucketUpperBoundsMs)
}

func (l *ledger) cellsOf(hour time.Time) hourCells {
	cells, ok := l.hours[hour]
	if !ok {
		cells = hourCells{}
		l.hours[hour] = cells
	}
	return cells
}

func (l *ledger) add(req core.Request, hour time.Time, ms int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cells := l.cellsOf(hour)
	cells.cell(cellKey{method: core.KnownMethod(req.Method), route: req.Route}).record(ms, req)
	if req.Authenticated {
		cells.cell(authenticatedKey()).record(ms, req)
	}
}

func (h hourCells) cell(key cellKey) *cell {
	if _, ok := h[key]; !ok && (h.routeRows() >= maxOutcomeKeys || key.nameLen() > core.MaxRowNameLen) && key != authenticatedKey() {
		key = overflowKey()
	}
	if c, ok := h[key]; ok {
		return c
	}
	c := newCell()
	h[key] = c
	return c
}

func (h hourCells) routeRows() int {
	rows := len(h)
	for _, special := range []cellKey{authenticatedKey(), overflowKey()} {
		if _, ok := h[special]; ok {
			rows--
		}
	}
	return rows
}

func (c *cell) record(ms int64, req core.Request) {
	if i := statusClassIndex(req.Status); i >= 0 {
		c.count[i]++
	}
	c.sumMs += uint64(ms)
	c.buckets[bucketIndex(ms)]++
	if req.RejectReason == "" && req.Status < failureFloor {
		return
	}
	key := reasonKey{reason: req.RejectReason}
	if key.reason == "" {
		key.status = req.Status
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

func (k cellKey) nameLen() int {
	if k.method == "" {
		return utf8.RuneCountInString(k.route)
	}
	return utf8.RuneCountInString(k.method) + 1 + utf8.RuneCountInString(k.route)
}

func (k cellKey) name() string {
	if k.method == "" {
		return k.route
	}
	return k.method + " " + k.route
}

func (k reasonKey) name() string {
	if k.reason != "" {
		return k.reason
	}
	return core.StatusReason(k.status)
}

func (c *cell) delta(hour time.Time, route string) core.OutcomeDelta {
	d := core.OutcomeDelta{
		Hour: hour, Route: route, Count2xx: c.count[class2xx], Count4xx: c.count[class4xx], Count5xx: c.count[class5xx],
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
		for key, c := range cells {
			out = append(out, c.delta(hour, key.name()))
		}
	}
	slices.SortFunc(out, func(a, b core.OutcomeDelta) int {
		if byHour := a.Hour.Compare(b.Hour); byHour != 0 {
			return byHour
		}
		return strings.Compare(a.Route, b.Route)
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
		l.cellsOf(d.Hour).cell(keyOfRow(d.Route)).restore(d)
	}
}

func keyOfRow(name string) cellKey {
	if method, route, ok := strings.Cut(name, " "); ok && core.KnownMethod(method) == method {
		return cellKey{method: method, route: route}
	}
	return cellKey{route: name}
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

package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	AuthenticatedRoute = "any authenticated"
	overflowOutcome    = "overflow"
	otherReason        = "other"
	maxOutcomeKeys     = 256
	maxStatusReasons   = 16
	maxReasons         = 32
	failureFloor       = 400
)

type cellKey struct {
	method string
	route  string
}

func authenticatedKey() cellKey {
	return cellKey{route: AuthenticatedRoute}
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

type rowKey struct {
	hour  time.Time
	route string
}

type ledger struct {
	mu    sync.Mutex
	hours map[time.Time]hourCells
	carry map[rowKey]*core.OutcomeDelta
}

func newLedger() *ledger {
	return &ledger{hours: map[time.Time]hourCells{}, carry: map[rowKey]*core.OutcomeDelta{}}
}

func bucketIndex(ms int64) int {
	return sort.Search(len(bucketUpperBoundsMs), func(i int) bool { return ms <= bucketUpperBoundsMs[i] })
}

func (l *ledger) add(req core.Request, hour time.Time, ms int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cells, ok := l.hours[hour]
	if !ok {
		cells = hourCells{}
		l.hours[hour] = cells
	}
	cells.cell(cellKey{method: core.KnownMethod(req.Method), route: req.Route}).record(ms, req)
	if req.Authenticated {
		cells.cell(authenticatedKey()).record(ms, req)
	}
}

func (h hourCells) cell(key cellKey) *cell {
	if _, ok := h[key]; !ok && (len(h) >= maxOutcomeKeys || key.nameLen() > core.MaxRowNameLen) && key != authenticatedKey() {
		key = cellKey{route: overflowOutcome}
	}
	if c, ok := h[key]; ok {
		return c
	}
	c := newCell()
	h[key] = c
	return c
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
		return len(k.route)
	}
	return len(k.method) + 1 + len(k.route)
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
	hours, carry := l.hours, l.carry
	l.hours, l.carry = map[time.Time]hourCells{}, map[rowKey]*core.OutcomeDelta{}
	l.mu.Unlock()
	merged := carry
	for hour, cells := range hours {
		for key, c := range cells {
			d := c.delta(hour, key.name())
			into, ok := merged[rowKey{hour: hour, route: d.Route}]
			if !ok {
				merged[rowKey{hour: hour, route: d.Route}] = &d
				continue
			}
			into.Merge(d)
		}
	}
	out := make([]core.OutcomeDelta, 0, len(merged))
	for _, d := range merged {
		out = append(out, *d)
	}
	slices.SortFunc(out, func(a, b core.OutcomeDelta) int {
		if byHour := a.Hour.Compare(b.Hour); byHour != 0 {
			return byHour
		}
		return strings.Compare(a.Route, b.Route)
	})
	return out
}

func (l *ledger) restore(deltas []core.OutcomeDelta) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, d := range deltas {
		key := rowKey{hour: d.Hour, route: d.Route}
		into, ok := l.carry[key]
		if !ok {
			into = &core.OutcomeDelta{Hour: d.Hour, Route: d.Route, Buckets: map[string]uint64{}, Reasons: map[string]uint64{}}
			l.carry[key] = into
		}
		into.Merge(d)
	}
}

package goapi

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"
)

const maxEventBytes = 1 << 20

var ErrFrameTooLarge = errors.New("goapi: sse event frame exceeds max size")

type sseDecoder struct {
	sc   *bufio.Scanner
	data strings.Builder
}

func newSSEDecoder(r io.Reader) *sseDecoder {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxEventBytes)
	return &sseDecoder{sc: sc}
}

func (d *sseDecoder) next() (domain.Event, error) {
	for d.sc.Scan() {
		line := d.sc.Text()
		var accumulateErr error
		if line != "" {
			accumulateErr = d.accumulate(line)
		}
		if accumulateErr != nil {
			return domain.Event{}, accumulateErr
		}
		if line != "" {
			continue
		}
		if ev, ok := d.flush(); ok {
			return ev, nil
		}
	}
	if err := d.sc.Err(); err != nil {
		return domain.Event{}, fmt.Errorf("goapi next: %w", err)
	}
	return domain.Event{}, io.EOF
}

func (d *sseDecoder) accumulate(line string) error {
	name, value := splitField(line)
	if name != "data" {
		return nil
	}
	extra := len(value)
	if d.data.Len() > 0 {
		extra++
	}
	if d.data.Len()+extra > maxEventBytes {
		return ErrFrameTooLarge
	}
	if d.data.Len() > 0 {
		d.data.WriteByte('\n')
	}
	d.data.WriteString(value)
	return nil
}

func (d *sseDecoder) flush() (domain.Event, bool) {
	raw := d.data.String()
	d.data.Reset()
	if raw == "" {
		return domain.Event{}, false
	}
	var wire TapEventDTO
	if err := json.Unmarshal([]byte(raw), &wire); err != nil {
		return domain.Event{}, false
	}
	ev := fromTapEvent(wire)
	ev.CorrID = sanitizeCorrID(ev.CorrID)
	return ev, true
}

func splitField(line string) (name, value string) {
	idx := strings.IndexByte(line, ':')
	if idx < 0 {
		return line, ""
	}
	return line[:idx], strings.TrimPrefix(line[idx+1:], " ")
}

const (
	streamIdleTimeout = 60 * time.Second
	reconnectGrace    = 10 * time.Second
)

var ErrStreamIdle = errors.New("goapi: sse stream silent past idle timeout")

type Clock struct {
	Now      clock.Func
	NewTimer clock.TimerFunc
}

type outage struct {
	clk         Clock
	since       time.Time
	connectedAt time.Time
}

func (o *outage) connected() { o.connectedAt = o.clk.Now() }

func (o *outage) dropped() domain.Status {
	if o.since.IsZero() || o.clk.Now().Sub(o.connectedAt) > reconnectGrace {
		o.since = o.clk.Now()
	}
	return o.status()
}

func (o *outage) status() domain.Status {
	if o.since.IsZero() || o.clk.Now().Sub(o.since) >= reconnectGrace {
		return domain.StatusDown
	}
	return domain.StatusConnecting
}

type idleWatchdog struct {
	newTimer clock.TimerFunc
	body     io.ReadCloser
	activity chan struct{}
	done     chan struct{}
	silent   atomic.Bool
}

func watchIdle(ctx context.Context, newTimer clock.TimerFunc, body io.ReadCloser) *idleWatchdog {
	watchdog := &idleWatchdog{newTimer: newTimer, body: body, activity: make(chan struct{}, 1), done: make(chan struct{})}
	background.Go(ctx, "goapi.sse.idle_watchdog", func() { watchdog.watch(ctx) })
	return watchdog
}

func (w *idleWatchdog) Read(p []byte) (int, error) {
	n, err := w.body.Read(p)
	if n > 0 {
		select {
		case w.activity <- struct{}{}:
		default:
		}
	}
	return n, err
}

func (w *idleWatchdog) watch(ctx context.Context) {
	silence, stopSilence := w.newTimer(streamIdleTimeout)
	for {
		select {
		case <-ctx.Done():
			stopSilence()
			_ = w.body.Close()
			return
		case <-w.done:
			stopSilence()
			return
		case <-w.activity:
			stopSilence()
			silence, stopSilence = w.newTimer(streamIdleTimeout)
		case <-silence:
			w.silent.Store(true)
			_ = w.body.Close()
			return
		}
	}
}

func (w *idleWatchdog) stop() { close(w.done) }

func (w *idleWatchdog) cause(readErr error) error {
	if w.silent.Load() {
		return ErrStreamIdle
	}
	return readErr
}

type streamHealth struct {
	status domain.Status
	err    error
}

type healthCell struct {
	current atomic.Pointer[streamHealth]
}

func (h *healthCell) load() streamHealth {
	if current := h.current.Load(); current != nil {
		return *current
	}
	return streamHealth{status: domain.StatusConnecting}
}

func (h *healthCell) publish(status domain.Status, err error) {
	h.current.Store(&streamHealth{status: status, err: err})
}

func (o *outage) untilDown() (time.Duration, bool) {
	if o.since.IsZero() {
		return 0, false
	}
	left := reconnectGrace - o.clk.Now().Sub(o.since)
	return left, left > 0
}

func sleepThroughOutage(ctx context.Context, backoff time.Duration, o *outage, h *healthCell) error {
	if backoff <= 0 {
		return ctx.Err()
	}
	retry, stopRetry := o.clk.NewTimer(backoff)
	defer stopRetry()
	var graceExpired <-chan time.Time
	if left, ok := o.untilDown(); ok && left < backoff {
		grace, stopGrace := o.clk.NewTimer(left)
		defer stopGrace()
		graceExpired = grace
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-retry:
			return nil
		case <-graceExpired:
			graceExpired = nil
			h.publish(o.status(), h.load().err)
		}
	}
}

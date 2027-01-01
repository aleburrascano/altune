package cache_test

import (
	"altune/api/search/internal/adapters/cache"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type scriptedRedis struct {
	single func(cmd goredis.Cmder)
}

func (scriptedRedis) DialHook(next goredis.DialHook) goredis.DialHook { return next }

func (h scriptedRedis) ProcessHook(goredis.ProcessHook) goredis.ProcessHook {
	return func(_ context.Context, cmd goredis.Cmder) error {
		h.single(cmd)
		return cmd.Err()
	}
}

func (scriptedRedis) ProcessPipelineHook(goredis.ProcessPipelineHook) goredis.ProcessPipelineHook {
	return func(context.Context, []goredis.Cmder) error { return nil }
}

func scriptedClient(t *testing.T, hook scriptedRedis) *goredis.Client {
	t.Helper()
	client := goredis.NewClient(&goredis.Options{Addr: "127.0.0.1:1"})
	client.AddHook(hook)
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func replyErr(err error) scriptedRedis {
	return scriptedRedis{single: func(cmd goredis.Cmder) { cmd.SetErr(err) }}
}

func replyString(val string) scriptedRedis {
	return scriptedRedis{single: func(cmd goredis.Cmder) {
		if s, ok := cmd.(*goredis.StringCmd); ok {
			s.SetVal(val)
		}
	}}
}

type signalProbe struct {
	ops   *telemetry.LabeledCounter
	clock time.Time
	logs  *logging.Capture
}

func (p *signalProbe) signal() *cache.Signal {
	return cache.NewSignal(p.ops, func() time.Time { return p.clock })
}

func (p *signalProbe) counter(name string) string {
	return strconv.FormatInt(p.ops.Values()[name], 10)
}

func newSignalProbe(t *testing.T) *signalProbe {
	t.Helper()
	return &signalProbe{
		ops:   telemetry.NewRegistry().LabeledCounter("discovery_cache_ops"),
		clock: time.Unix(1_700_000_000, 0),
		logs:  logging.CaptureText(t, slog.LevelInfo),
	}
}

func TestCacheSignal_RedisNilIsCountedMissAndNotLogged(t *testing.T) {
	probe := newSignalProbe(t)
	c := built(cache.NewRedisTrackerIndexCache(scriptedClient(t, replyErr(goredis.Nil)), probe.signal()))

	if _, hit := c.Get(t.Context()); hit {
		t.Fatal("Get hit, want clean miss")
	}
	if probe.logs.Len() != 0 {
		t.Errorf("redis.Nil was logged: %q", probe.logs.String())
	}
	if got := probe.counter("trackers:hub.miss"); got != "1" {
		t.Errorf("miss counter = %s, want 1", got)
	}
	if got := probe.counter("trackers:hub.error"); got != "0" {
		t.Errorf("error counter = %s, want 0", got)
	}
}

func TestCacheSignal_RedisFailureIsLoggedAndCounted(t *testing.T) {
	probe := newSignalProbe(t)
	c := built(cache.NewRedisTrackerIndexCache(scriptedClient(t, replyErr(errors.New("connection refused"))), probe.signal()))

	if _, hit := c.Get(t.Context()); hit {
		t.Fatal("Get hit, want degraded miss")
	}
	if !strings.Contains(probe.logs.String(), "discovery.cache_error") {
		t.Errorf("no error log emitted: %q", probe.logs.String())
	}
	if got := probe.counter("trackers:hub.error"); got != "1" {
		t.Errorf("error counter = %s, want 1", got)
	}
}

func TestCacheSignal_CorruptEntryIsLoggedAsDecodeErrorAndMisses(t *testing.T) {
	probe := newSignalProbe(t)
	c := built(cache.NewRedisTrackerIndexCache(scriptedClient(t, replyString("{not json")), probe.signal()))

	if _, hit := c.Get(t.Context()); hit {
		t.Fatal("Get hit, want miss")
	}
	if !strings.Contains(probe.logs.String(), "op=decode") {
		t.Errorf("decode failure not logged: %q", probe.logs.String())
	}
	if got := probe.counter("trackers:hub.error"); got != "1" {
		t.Errorf("error counter = %s, want 1", got)
	}
}

func TestCacheSignal_SetFailureReturnsErrorAndIsLogged(t *testing.T) {
	probe := newSignalProbe(t)
	c := built(cache.NewRedisTrackerIndexCache(scriptedClient(t, replyErr(errors.New("readonly replica"))), probe.signal()))

	if err := c.Set(t.Context(), map[string]string{"a": "b"}, time.Hour); err == nil {
		t.Fatal("Set swallowed the redis error")
	}
	if !strings.Contains(probe.logs.String(), "op=set") {
		t.Errorf("set failure not logged: %q", probe.logs.String())
	}
	if got := probe.counter("trackers:hub.error"); got != "1" {
		t.Errorf("error counter = %s, want 1", got)
	}
}

func TestCacheSignal_ErrorLogRateLimitedPerOpThenResumes(t *testing.T) {
	probe := newSignalProbe(t)
	c := built(cache.NewRedisTrackerIndexCache(scriptedClient(t, replyErr(errors.New("connection refused"))), probe.signal()))
	ctx := t.Context()
	start := probe.clock
	logged := func() int { return strings.Count(probe.logs.String(), "discovery.cache_error") }

	for range 3 {
		_, _ = c.Get(ctx)
	}
	if n := logged(); n != 1 {
		t.Fatalf("logged %d lines for repeated get failures inside the interval, want 1", n)
	}
	_ = c.Set(ctx, map[string]string{"a": "b"}, time.Hour)
	if n := logged(); n != 2 {
		t.Fatalf("logged %d lines, want 2: a new op logs once", n)
	}
	probe.clock = start.Add(30*time.Second - time.Millisecond)
	_, _ = c.Get(ctx)
	if n := logged(); n != 2 {
		t.Fatalf("logged %d lines just inside the 30s interval, want 2", n)
	}
	probe.clock = start.Add(30 * time.Second)
	_, _ = c.Get(ctx)
	if n := logged(); n != 3 {
		t.Errorf("logged %d lines once the 30s interval passed, want 3", n)
	}
	if got := probe.counter("trackers:hub.error"); got != "6" {
		t.Errorf("error counter = %s, want 6 (every failure counts)", got)
	}
}

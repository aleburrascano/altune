package youtubemusic_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/platform/outbound/internal/adapters/youtubemusic"
	"altune/api/shared/clock"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

const (
	budgetRedisKey = "ytminnertube:budget"
	minIntervalVar = "YTM_INNERTUBE_MIN_INTERVAL"
	cooldownVar    = "YTM_INNERTUBE_COOLDOWN"
	redisURLVar    = "REDIS_URL"
)

type budgetCaller interface {
	Wait(ctx context.Context) error
	CoolDown(ctx context.Context) error
	Transport(base http.RoundTripper) http.RoundTripper
}

func budgetOn(t *testing.T, server *miniredis.Miniredis, settings youtubemusic.Settings) budgetCaller {
	t.Helper()
	client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	budget, err := youtubemusic.NewBudget(client, settings, clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	return budget
}

type retryingBase struct{ http.RoundTripper }

func (retryingBase) RetriesRequests() bool { return true }

func TestBudgetTransport_ReportsWhetherTheTransportItWrapsRetries(t *testing.T) {
	budget := budgetOn(t, miniredis.RunT(t), youtubemusic.Settings{MinInterval: time.Millisecond})
	none := egress.Policy{Timeout: time.Second, Retry: egress.RetryNone, Breaker: egress.BreakerNone}

	if _, err := egress.NewClient("probe", none, budget.Transport(retryingBase{http.DefaultTransport})); !errors.Is(err, egress.ErrTransportRetries) {
		t.Fatalf("over a retrying transport err = %v, want ErrTransportRetries", err)
	}
	if _, err := egress.NewClient("probe", none, budget.Transport(nil)); err != nil {
		t.Fatalf("over a plain transport: %v", err)
	}
}

func TestBudget_TwoCallersShareOneBucket(t *testing.T) {
	server := miniredis.RunT(t)
	interval := 300 * time.Millisecond
	app := budgetOn(t, server, youtubemusic.Settings{MinInterval: interval})
	tool := budgetOn(t, server, youtubemusic.Settings{MinInterval: interval})

	start := clock.Now()
	for _, caller := range []budgetCaller{app, tool, app, tool} {
		if err := caller.Wait(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := clock.Now().Sub(start); elapsed < 3*interval-50*time.Millisecond {
		t.Fatalf("four calls from two callers took %v, want at least %v", elapsed, 3*interval)
	}
}

func TestBudgetTransport_A403MakesTheNextCallWaitForTheCooldown(t *testing.T) {
	forbidden := true
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if forbidden {
			forbidden = false
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	t.Cleanup(upstream.Close)
	cooldown := 400 * time.Millisecond
	budget := budgetOn(t, miniredis.RunT(t), youtubemusic.Settings{Cooldown: cooldown})
	client := &http.Client{Transport: budget.Transport(http.DefaultTransport)}

	get := func() int {
		resp, err := timingtest.GetVia(t, client, upstream.URL)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if status := get(); status != http.StatusForbidden {
		t.Fatalf("first status %d, want 403", status)
	}
	start := clock.Now()
	get()
	if elapsed := clock.Now().Sub(start); elapsed < cooldown-50*time.Millisecond {
		t.Fatalf("next call went out after %v, want at least %v", elapsed, cooldown)
	}
}

func TestBudget_RefusesACallThatCannotBeServedBeforeItsDeadline(t *testing.T) {
	budget := budgetOn(t, miniredis.RunT(t), youtubemusic.Settings{MinInterval: time.Minute})
	if err := budget.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := budget.Wait(ctx); !errors.Is(err, youtubemusic.ErrBudgetRefused) {
		t.Fatalf("got %v, want ErrBudgetRefused", err)
	}
}

func TestBudgetTransport_FailsClosedWhenRedisIsDown(t *testing.T) {
	server := miniredis.RunT(t)
	budget := budgetOn(t, server, youtubemusic.Settings{})
	server.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the upstream was called without a budget")
	}))
	t.Cleanup(upstream.Close)
	client := &http.Client{Transport: budget.Transport(nil)}
	if resp, err := timingtest.GetVia(t, client, upstream.URL); err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected an error with redis down")
	}
}

func TestToolClient_SettingsFromEnv(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		want    youtubemusic.Settings
		wantErr bool
	}{
		{"defaults", nil, youtubemusic.Settings{MinInterval: 2 * time.Second, Cooldown: 10 * time.Minute}, false},
		{"both set", map[string]string{minIntervalVar: "5s", cooldownVar: "1m"}, youtubemusic.Settings{MinInterval: 5 * time.Second, Cooldown: time.Minute}, false},
		{"bad interval", map[string]string{minIntervalVar: "fast"}, youtubemusic.Settings{}, true},
		{"negative cooldown", map[string]string{cooldownVar: "-1s"}, youtubemusic.Settings{}, true},
	}
	server := miniredis.RunT(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := func(k string) string {
				if k == redisURLVar {
					return "redis://" + server.Addr()
				}
				return tc.env[k]
			}
			_, got, err := youtubemusic.ToolClient(t.Context(), env, time.Second)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestToolClient_RefusesToRunWithoutRedis(t *testing.T) {
	_, _, err := youtubemusic.ToolClient(t.Context(), func(string) string { return "" }, time.Second)
	if err == nil || !strings.Contains(err.Error(), redisURLVar+" is not set") {
		t.Fatalf("got %v, want the missing REDIS_URL refusal", err)
	}
}

func TestToolClient_PacesThroughTheSharedBucket(t *testing.T) {
	server := miniredis.RunT(t)
	env := func(key string) string {
		return map[string]string{redisURLVar: "redis://" + server.Addr(), minIntervalVar: "300ms"}[key]
	}
	client, settings, err := youtubemusic.ToolClient(t.Context(), env, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(upstream.Close)
	app := budgetOn(t, server, settings)
	if err := app.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	start := clock.Now()
	resp, err := timingtest.GetVia(t, client, upstream.URL)
	if err == nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, egress.ErrNonPublicAddr) {
		t.Fatalf("err = %v, want the tool client to refuse a loopback dial", err)
	}
	if elapsed := clock.Now().Sub(start); elapsed < 250*time.Millisecond {
		t.Fatalf("tool call went out %v after the app's, want the shared 300ms spacing", elapsed)
	}
}

func TestNewBudget_NeedsARedisClient(t *testing.T) {
	if _, err := youtubemusic.NewBudget(nil, youtubemusic.Settings{}, clock.Now, clock.Sleep); err == nil {
		t.Fatal("expected an error for a nil client")
	}
}

func TestNewBudget_RefusesANilClock(t *testing.T) {
	client := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = client.Close() })

	budget, err := youtubemusic.NewBudget(client, youtubemusic.Settings{}, nil, clock.Sleep)

	if err == nil || !strings.Contains(err.Error(), "requires a clock") || budget != nil || !strings.Contains(err.Error(), "NewBudget") {
		t.Fatalf("NewBudget(nil clock) = (%v, %v), want ErrClockRequired naming the constructor and no budget", budget, err)
	}
}

func TestNewBudget_RefusesANilSleeper(t *testing.T) {
	client := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = client.Close() })

	budget, err := youtubemusic.NewBudget(client, youtubemusic.Settings{}, clock.Now, nil)

	if err == nil || !strings.Contains(err.Error(), "requires a sleeper") || budget != nil {
		t.Fatalf("NewBudget(nil sleeper) = (%v, %v), want ErrSleeperRequired and no budget", budget, err)
	}
	if !strings.Contains(err.Error(), "NewBudget") {
		t.Fatalf("error %q does not name the constructor", err)
	}
}

func TestBudget_WaitsThroughTheSleeperItWasGiven(t *testing.T) {
	server := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	var asked []time.Duration
	budget, err := youtubemusic.NewBudget(client, youtubemusic.Settings{MinInterval: time.Hour}, clock.Now, func(_ context.Context, d time.Duration) error {
		asked = append(asked, d)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := budget.Wait(t.Context()); err != nil {
			t.Fatalf("Wait: %v", err)
		}
	}

	if len(asked) != 2 || asked[0] != 0 || asked[1] <= 0 {
		t.Fatalf("the sleeper was asked for %v, want a zero wait then a positive one", asked)
	}
}

func TestSettings_DescribeNamesTheSharedPaceAndCooldown(t *testing.T) {
	got := youtubemusic.Settings{MinInterval: 2 * time.Second, Cooldown: 10 * time.Minute}.Describe()
	want := "shared InnerTube budget: one call per 2s across the app and the tools, 10m0s cooldown after a 403"
	if got != want {
		t.Fatalf("Describe() = %q, want %q", got, want)
	}
}

func TestBudget_RefusesASlotThatLeavesNoTimeForTheRequestWithoutReservingIt(t *testing.T) {
	server := miniredis.RunT(t)
	budget := budgetOn(t, server, youtubemusic.Settings{MinInterval: 9900 * time.Millisecond})
	if err := budget.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	slotBefore, err := server.Get(budgetRedisKey)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := budget.Wait(ctx); !errors.Is(err, youtubemusic.ErrBudgetRefused) {
		t.Fatalf("slot 9.9s out under a 10s deadline: got %v, want ErrBudgetRefused", err)
	}
	if slotAfter, _ := server.Get(budgetRedisKey); slotAfter != slotBefore {
		t.Fatalf("refused call moved the next slot from %s to %s, want it left alone", slotBefore, slotAfter)
	}
}

func TestBudgetTransport_TakesOneSlotWhenTheCallerReservedFirst(t *testing.T) {
	const interval = 200 * time.Millisecond
	cases := []struct {
		name    string
		prepare func(context.Context, *http.Client) (context.Context, error)
	}{
		{name: "caller reserved first", prepare: youtubemusic.ReserveSlot},
		{name: "caller did not reserve", prepare: func(ctx context.Context, _ *http.Client) (context.Context, error) { return ctx, nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { requireOneSlotTaken(t, interval, tc.prepare) })
	}
}

func requireOneSlotTaken(t *testing.T, interval time.Duration, prepare func(context.Context, *http.Client) (context.Context, error)) {
	t.Helper()
	server := miniredis.RunT(t)
	budget := budgetOn(t, server, youtubemusic.Settings{MinInterval: interval})
	upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(upstream.Close)
	client := &http.Client{Transport: budget.Transport(http.DefaultTransport)}
	if err := budget.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	slotBefore := slotMillis(t, server)

	ctx, err := prepare(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstream.URL, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	if taken := slotMillis(t, server) - slotBefore; taken != interval.Milliseconds() {
		t.Fatalf("the call advanced the next slot by %dms, want exactly one interval of %v", taken, interval)
	}
}

func slotMillis(t *testing.T, server *miniredis.Miniredis) int64 {
	t.Helper()
	raw, err := server.Get(budgetRedisKey)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return slot
}

func TestBudget_CoolDownSucceedsOnALiveRedisAndNamesTheScriptWhenRedisIsDown(t *testing.T) {
	server := miniredis.RunT(t)
	budget := budgetOn(t, server, youtubemusic.Settings{Cooldown: time.Minute})

	if err := budget.CoolDown(t.Context()); err != nil {
		t.Fatalf("CoolDown on a live redis = %v, want nil", err)
	}
	server.Close()
	err := budget.CoolDown(t.Context())
	if err == nil || !strings.Contains(err.Error(), "cooldown script") {
		t.Fatalf("CoolDown with redis down = %v, want an error naming the cooldown script", err)
	}
}

func TestToolClient_RefusesANonPositiveTimeout(t *testing.T) {
	server := miniredis.RunT(t)
	env := func(key string) string { return map[string]string{redisURLVar: "redis://" + server.Addr()}[key] }

	_, _, err := youtubemusic.ToolClient(t.Context(), env, 0)

	if !errors.Is(err, egress.ErrClientTimeoutRequired) {
		t.Fatalf("got %v, want ErrClientTimeoutRequired", err)
	}
}

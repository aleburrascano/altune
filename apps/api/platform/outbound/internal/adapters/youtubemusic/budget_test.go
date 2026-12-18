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
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

const budgetRedisKey = "ytminnertube:budget"

type budgetCaller interface {
	Wait(ctx context.Context) error
	CoolDown(ctx context.Context) error
	Transport(base http.RoundTripper) http.RoundTripper
}

func budgetOn(t *testing.T, server *miniredis.Miniredis, settings youtubemusic.Settings) budgetCaller {
	t.Helper()
	client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	if settings.MinInterval == 0 {
		settings.MinInterval = time.Millisecond
	}
	if settings.Cooldown == 0 {
		settings.Cooldown = time.Minute
	}
	budget, err := youtubemusic.NewBudget(client, settings, clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	return budget
}

func TestNewBudget_RefusesASettingThatWouldPaceNothing(t *testing.T) {
	client := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = client.Close() })
	for name, settings := range map[string]youtubemusic.Settings{
		"no interval": {Cooldown: time.Minute},
		"no cooldown": {MinInterval: time.Second},
		"negative":    {MinInterval: -time.Second, Cooldown: time.Minute},
	} {
		budget, err := youtubemusic.NewBudget(client, settings, clock.Now, clock.Sleep)

		if err == nil || budget != nil {
			t.Errorf("%s: NewBudget = (%v, %v), want a refusal so a missing setting never paces nothing", name, budget, err)
		}
	}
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

func frozenBudgets(t *testing.T, settings youtubemusic.Settings, count int) ([]budgetCaller, *[]time.Duration) {
	t.Helper()
	server := miniredis.RunT(t)
	server.SetTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	var asked []time.Duration
	sleep := func(_ context.Context, d time.Duration) error {
		asked = append(asked, d)
		return nil
	}
	budgets := make([]budgetCaller, 0, count)
	for range count {
		client := goredis.NewClient(&goredis.Options{Addr: server.Addr()})
		t.Cleanup(func() { _ = client.Close() })
		budget, err := youtubemusic.NewBudget(client, settings, clock.Now, sleep)
		if err != nil {
			t.Fatal(err)
		}
		budgets = append(budgets, budget)
	}
	return budgets, &asked
}

func TestBudget_TwoCallersShareOneBucket(t *testing.T) {
	interval := 300 * time.Millisecond
	budgets, asked := frozenBudgets(t, youtubemusic.Settings{MinInterval: interval, Cooldown: time.Minute}, 2)
	app, tool := budgets[0], budgets[1]

	for _, caller := range []budgetCaller{app, tool, app, tool} {
		if err := caller.Wait(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	want := []time.Duration{0, interval, 2 * interval, 3 * interval}
	if !slices.Equal(*asked, want) {
		t.Fatalf("four calls from two callers waited %v, want %v: one bucket for both", *asked, want)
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
	budgets, asked := frozenBudgets(t, youtubemusic.Settings{MinInterval: time.Millisecond, Cooldown: cooldown}, 1)
	client := &http.Client{Transport: budgets[0].Transport(http.DefaultTransport)}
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
	get()

	if len(*asked) != 2 || (*asked)[1] != cooldown {
		t.Fatalf("the sleeper was asked for %v, want the second call held for the %v cooldown", *asked, cooldown)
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

type countingBase struct{ calls int }

func (c *countingBase) RoundTrip(req *http.Request) (*http.Response, error) {
	c.calls++
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: http.Header{}, Request: req}, nil
}

func TestBudgetTransport_FailsClosedWhenRedisIsDown(t *testing.T) {
	server := miniredis.RunT(t)
	budget := budgetOn(t, server, youtubemusic.Settings{})
	server.Close()
	base := &countingBase{}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://music.youtube.com/youtubei/v1/search", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := budget.Transport(base).RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}

	if !errors.Is(err, youtubemusic.ErrBudgetUnavailable) || base.calls != 0 {
		t.Fatalf("with redis down err = %v and %d calls went out, want ErrBudgetUnavailable and none", err, base.calls)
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
	budget, err := youtubemusic.NewBudget(client, youtubemusic.Settings{MinInterval: time.Hour, Cooldown: time.Minute}, clock.Now, func(_ context.Context, d time.Duration) error {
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

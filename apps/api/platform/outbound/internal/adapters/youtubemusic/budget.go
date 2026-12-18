package youtubemusic

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	budgetKey            = "ytminnertube:budget"
	unlimitedWaitMillis  = -1
	refusedWaitMillis    = -1
	redisCommandDeadline = 3 * time.Second
	minRequestTime       = 3 * time.Second
)

var (
	ErrBudgetRefused     = errors.New("youtube music budget: the shared budget cannot serve this call before its deadline")
	ErrBudgetUnavailable = errors.New("youtube music budget: redis cannot serve the shared budget")
	errBudgetNeedsHost   = errors.New("youtube music budget: a budget needs a redis client")
	errSleeperRequired   = errors.New("youtube music budget: the budget requires a sleeper")
	errClockRequired     = errors.New("youtube music budget: the budget requires a clock")
	errSettingsMissing   = errors.New("youtube music budget: the budget requires a positive MinInterval and Cooldown")
)

var reserveScript = goredis.NewScript(`
local t = redis.call('TIME')
local now = t[1] * 1000 + math.floor(t[2] / 1000)
local slot = tonumber(redis.call('GET', KEYS[1]) or '0')
if slot < now then slot = now end
local wait = slot - now
local maxWait = tonumber(ARGV[2])
if maxWait >= 0 and wait > maxWait then return -1 end
local interval = tonumber(ARGV[1])
redis.call('SET', KEYS[1], string.format('%d', slot + interval), 'PX', wait + interval + 60000)
return wait
`)

var coolScript = goredis.NewScript(`
local t = redis.call('TIME')
local now = t[1] * 1000 + math.floor(t[2] / 1000)
local resumeAt = now + tonumber(ARGV[1])
local slot = tonumber(redis.call('GET', KEYS[1]) or '0')
if slot < resumeAt then
  redis.call('SET', KEYS[1], string.format('%d', resumeAt), 'PX', tonumber(ARGV[1]) + 60000)
end
return 0
`)

type Settings struct {
	MinInterval time.Duration
	Cooldown    time.Duration
}

type Budget struct {
	redis    *goredis.Client
	settings Settings
	now      clock.Func
	sleep    clock.Sleeper
}

func NewBudget(client *goredis.Client, settings Settings, now clock.Func, sleep clock.Sleeper) (*Budget, error) {
	if client == nil {
		return nil, errBudgetNeedsHost
	}
	if now == nil {
		return nil, fmt.Errorf("NewBudget: %w", errClockRequired)
	}
	if sleep == nil {
		return nil, fmt.Errorf("NewBudget: %w", errSleeperRequired)
	}
	if settings.MinInterval <= 0 || settings.Cooldown <= 0 {
		return nil, fmt.Errorf("NewBudget: %w", errSettingsMissing)
	}
	return &Budget{redis: client, settings: settings, now: now, sleep: sleep}, nil
}

func (b *Budget) Wait(ctx context.Context) error {
	reply, err := b.reserve(ctx)
	if err != nil {
		return fmt.Errorf("%w: reserve a slot: %w", ErrBudgetUnavailable, err)
	}
	if reply == refusedWaitMillis {
		return ErrBudgetRefused
	}
	return b.sleep(ctx, time.Duration(reply)*time.Millisecond)
}

func (b *Budget) reserve(ctx context.Context) (int64, error) {
	commandCtx, cancel := context.WithTimeout(ctx, redisCommandDeadline)
	defer cancel()
	reply, err := reserveScript.Run(commandCtx, b.redis, []string{budgetKey}, b.settings.MinInterval.Milliseconds(), b.maxWaitMillis(ctx)).Int64()
	if err != nil {
		return 0, fmt.Errorf("run the reserve script: %w", err)
	}
	return reply, nil
}

func (b *Budget) maxWaitMillis(ctx context.Context) int64 {
	deadline, ok := ctx.Deadline()
	if !ok {
		return unlimitedWaitMillis
	}
	return max((deadline.Sub(b.now()) - minRequestTime).Milliseconds(), 0)
}

func (b *Budget) CoolDown(ctx context.Context) error {
	commandCtx, cancel := background.Detach(ctx, redisCommandDeadline)
	defer cancel()
	if err := coolScript.Run(commandCtx, b.redis, []string{budgetKey}, b.settings.Cooldown.Milliseconds()).Err(); err != nil {
		return fmt.Errorf("run the cooldown script: %w", err)
	}
	return nil
}

func (b *Budget) Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = egress.NewGuardedTransport()
	}
	return budgetTransport{budget: b, base: base}
}

type budgetTransport struct {
	budget *Budget
	base   http.RoundTripper
}

type slotReservedKey struct{}

func ReserveSlot(ctx context.Context, client *http.Client) (context.Context, error) {
	if client == nil {
		return ctx, nil
	}
	transport, ok := client.Transport.(budgetTransport)
	if !ok {
		return ctx, nil
	}
	if err := transport.budget.Wait(ctx); err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, slotReservedKey{}, true), nil
}

func (t budgetTransport) RetriesRequests() bool {
	return egress.TransportRetries(t.base)
}

func (t budgetTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	reserved, _ := req.Context().Value(slotReservedKey{}).(bool)
	var waitErr error
	if !reserved {
		waitErr = t.budget.Wait(req.Context())
	}
	if waitErr != nil {
		return nil, waitErr
	}
	resp, err := t.base.RoundTrip(req)
	if err == nil && resp != nil && resp.StatusCode == http.StatusForbidden {
		t.startCooldown(req.Context())
	}
	return resp, err
}

func (t budgetTransport) startCooldown(ctx context.Context) {
	if err := t.budget.CoolDown(ctx); err != nil {
		slog.WarnContext(ctx, "youtube music budget: could not start the cooldown after a 403", logging.KeyError, err)
	}
}

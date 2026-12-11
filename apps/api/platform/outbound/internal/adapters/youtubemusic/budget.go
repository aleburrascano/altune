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

	sharedRedis "altune/api/shared/redis"

	goredis "github.com/redis/go-redis/v9"
)

const (
	budgetKey            = "ytminnertube:budget"
	minIntervalVarName   = "YTM_INNERTUBE_MIN_INTERVAL"
	cooldownVarName      = "YTM_INNERTUBE_COOLDOWN"
	redisURLVarName      = "REDIS_URL"
	toolRedisPoolSize    = 2
	defaultMinInterval   = 2 * time.Second
	defaultCooldown      = 10 * time.Minute
	unlimitedWaitMillis  = -1
	refusedWaitMillis    = -1
	redisCommandDeadline = 3 * time.Second
	minRequestTime       = 3 * time.Second
)

var (
	ErrBudgetRefused   = errors.New("ytminnertube: the shared budget cannot serve this call before its deadline")
	errBadMinInterval  = errors.New(minIntervalVarName + " must be a duration of zero or more, like 2s")
	errBadCooldown     = errors.New(cooldownVarName + " must be a duration of zero or more, like 10m")
	errNoRedisForTool  = errors.New(redisURLVarName + " is not set: the shared InnerTube budget lives in Redis")
	errBudgetNeedsHost = errors.New("ytminnertube: a budget needs a redis client")
	errSleeperRequired = errors.New("ytminnertube: the budget requires a sleeper")
	errClockRequired   = errors.New("ytminnertube: the budget requires a clock")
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

func settingsFromEnv(env func(string) string) (Settings, error) {
	interval, err := durationFromEnv(env, minIntervalVarName, defaultMinInterval, errBadMinInterval)
	if err != nil {
		return Settings{}, err
	}
	cooldown, err := durationFromEnv(env, cooldownVarName, defaultCooldown, errBadCooldown)
	if err != nil {
		return Settings{}, err
	}
	return Settings{MinInterval: interval, Cooldown: cooldown}, nil
}

func durationFromEnv(env func(string) string, name string, fallback time.Duration, bad error) (time.Duration, error) {
	raw := env(name)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0, bad
	}
	return d, nil
}

func ToolClient(ctx context.Context, env func(string) string, timeout time.Duration) (*http.Client, Settings, error) {
	if timeout <= 0 {
		return nil, Settings{}, egress.ErrClientTimeoutRequired
	}
	settings, err := settingsFromEnv(env)
	if err != nil {
		return nil, Settings{}, err
	}
	if env(redisURLVarName) == "" {
		return nil, Settings{}, errNoRedisForTool
	}
	budget, err := NewBudget(sharedRedis.NewClient(ctx, env(redisURLVarName), toolRedisPoolSize), settings, clock.Now, clock.Sleep)
	if err != nil {
		return nil, Settings{}, err
	}
	client, err := egress.NewClient("youtube-music-tool", egress.Policy{Timeout: timeout, Retry: egress.RetryNone, Breaker: egress.BreakerNone}, budget.Transport(nil))
	if err != nil {
		return nil, Settings{}, fmt.Errorf("new client: %w", err)
	}
	return client, settings, nil
}

func (s Settings) Describe() string {
	return fmt.Sprintf("shared InnerTube budget: one call per %v across the app and the tools, %v cooldown after a 403", s.MinInterval, s.Cooldown)
}

type sharedBudget struct {
	redis    *goredis.Client
	settings Settings
	now      clock.Func
	sleep    clock.Sleeper
}

func NewBudget(client *goredis.Client, settings Settings, now clock.Func, sleep clock.Sleeper) (*sharedBudget, error) {
	if client == nil {
		return nil, errBudgetNeedsHost
	}
	if now == nil {
		return nil, fmt.Errorf("NewBudget: %w", errClockRequired)
	}
	if sleep == nil {
		return nil, fmt.Errorf("NewBudget: %w", errSleeperRequired)
	}
	return &sharedBudget{redis: client, settings: settings, now: now, sleep: sleep}, nil
}

func (b *sharedBudget) Wait(ctx context.Context) error {
	reply, err := b.reserve(ctx)
	if err != nil {
		return fmt.Errorf("ytminnertube: reserve a slot: %w", err)
	}
	if reply == refusedWaitMillis {
		return ErrBudgetRefused
	}
	return b.sleep(ctx, time.Duration(reply)*time.Millisecond)
}

func (b *sharedBudget) reserve(ctx context.Context) (int64, error) {
	commandCtx, cancel := context.WithTimeout(ctx, redisCommandDeadline)
	defer cancel()
	reply, err := reserveScript.Run(commandCtx, b.redis, []string{budgetKey}, b.settings.MinInterval.Milliseconds(), b.maxWaitMillis(ctx)).Int64()
	if err != nil {
		return 0, fmt.Errorf("run the reserve script: %w", err)
	}
	return reply, nil
}

func (b *sharedBudget) maxWaitMillis(ctx context.Context) int64 {
	deadline, ok := ctx.Deadline()
	if !ok {
		return unlimitedWaitMillis
	}
	return max((deadline.Sub(b.now()) - minRequestTime).Milliseconds(), 0)
}

func (b *sharedBudget) CoolDown(ctx context.Context) error {
	commandCtx, cancel := background.Detach(ctx, redisCommandDeadline)
	defer cancel()
	if err := coolScript.Run(commandCtx, b.redis, []string{budgetKey}, b.settings.Cooldown.Milliseconds()).Err(); err != nil {
		return fmt.Errorf("run the cooldown script: %w", err)
	}
	return nil
}

func (b *sharedBudget) Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = egress.NewGuardedTransport()
	}
	return budgetTransport{budget: b, base: base}
}

type budgetTransport struct {
	budget *sharedBudget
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
	r, ok := t.base.(interface{ RetriesRequests() bool })
	return ok && r.RetriesRequests()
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
		slog.WarnContext(ctx, "ytminnertube: could not start the cooldown after a 403", logging.KeyError, err)
	}
}

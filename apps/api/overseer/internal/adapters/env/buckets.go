package env

import (
	"altune/api/overseer/internal/adapters/goapi"
	"altune/api/overseer/internal/adapters/oci"
	"altune/api/overseer/internal/adapters/probe"
	"altune/api/overseer/internal/adapters/vmfacts"
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"strings"
	"time"
)

type Clock struct {
	Now       clock.Func
	NewTicker clock.TickerFunc
	NewTimer  clock.TimerFunc
}

func Buckets(ctx context.Context, cfg *Config, getenv func(string) string, tokens core.TokenSource, clk Clock) []core.Bucket {
	api := goAPI{base: strings.TrimSpace(getenv("OVERSEER_GOAPI_URL")), tokens: tokens, clk: goapi.Clock{Now: clk.Now, NewTimer: clk.NewTimer}}
	return []core.Bucket{
		shell.NewHeartbeatBucket(shell.HeartbeatDeps{Now: clk.Now}),
		shell.NewLiveActivityBucket(shell.LiveActivityDeps{Source: api.eventStream(ctx, "liveactivity")}),
		shell.NewLogsBucket(shell.LogsDeps{Source: api.logStream(ctx), MinLevel: getenv("OVERSEER_LOGS_MIN_LEVEL")}),
		shell.NewUsageBucket(shell.UsageDeps{Source: api.eventStream(ctx, "usage"), Now: clk.Now}),
		backendPerf(ctx, api, clk),
		domainQuality(ctx, api, clk),
		postgresBucket(ctx, api, clk),
		vmStorageBucket(ctx, getenv, clk),
		costBucket(ctx, cfg, api, clk),
		reliabilityBucket(ctx, api, getenv, clk),
		securityBucket(ctx, api, getenv, clk),
	}
}

type goAPI struct {
	base   string
	tokens core.TokenSource
	clk    goapi.Clock
}

type eventStream interface {
	Run(ctx context.Context) error
	Events() <-chan core.Event
	Status() core.Status
	Health() (core.Status, error)
	Drain() []core.Event
	Dropped() int
}

func (a goAPI) eventStream(ctx context.Context, bucket string) eventStream {
	if a.base == "" {
		return nil
	}
	c, err := goapi.NewConsumer(a.base, a.tokens, a.clk, goapi.DefaultBackoff(), goapi.StreamSettings{})
	if err != nil {
		slog.WarnContext(ctx, bucket+": invalid OVERSEER_GOAPI_URL, degrading to source-down", logging.KeyError, err)
		return nil
	}
	return c
}

type logStream interface {
	Run(ctx context.Context) error
	Records() <-chan core.LogRecord
	Status() core.Status
	Health() (core.Status, error)
	Drain() []core.LogRecord
	Dropped() int
}

func (a goAPI) logStream(ctx context.Context) logStream {
	if a.base == "" {
		return nil
	}
	c, err := goapi.NewLogsConsumer(a.base, a.tokens, a.clk, goapi.DefaultBackoff(), goapi.StreamSettings{})
	if err != nil {
		slog.WarnContext(ctx, "logs: invalid OVERSEER_GOAPI_URL, degrading to source-down", logging.KeyError, err)
		return nil
	}
	return c
}

func (a goAPI) client(ctx context.Context, warning string) *goapi.Client {
	if a.base == "" {
		return nil
	}
	c, err := goapi.New(a.base, a.tokens, goapi.ClientSettings{})
	if err != nil {
		slog.WarnContext(ctx, warning, logging.KeyError, err)
		return nil
	}
	return c
}

func backendPerf(ctx context.Context, api goAPI, clk Clock) *shell.BackendPerfBucket {
	deps := shell.BackendPerfDeps{Now: clk.Now}
	if c := api.client(ctx, "backendperf: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		deps.Reader = c
	}
	return shell.NewBackendPerfBucket(deps)
}

func domainQuality(ctx context.Context, api goAPI, clk Clock) *shell.DomainQualityBucket {
	deps := shell.DomainQualityDeps{Now: clk.Now}
	if c := api.client(ctx, "domainquality: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		deps.Reader = c
		deps.SLOs = c
	}
	return shell.NewDomainQualityBucket(deps)
}

func postgresBucket(ctx context.Context, api goAPI, clk Clock) *shell.PostgresBucket {
	deps := shell.PostgresDeps{Now: clk.Now}
	if c := api.client(ctx, "postgres: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		deps.Reader = c
	}
	return shell.NewPostgresBucket(deps)
}

func vmStorageBucket(ctx context.Context, getenv func(string) string, clk Clock) *shell.VMStorageBucket {
	deps := shell.VMStorageDeps{Now: clk.Now, MaxFactsAge: intervalEnv(ctx, getenv, "vmstorage", "OVERSEER_VM_FACTS_MAX_AGE")}
	if path := strings.TrimSpace(getenv("OVERSEER_VM_FACTS_FILE")); path != "" {
		deps.Reader = vmfacts.NewReader(path)
	}
	return shell.NewVMStorageBucket(deps)
}

func securityBucket(ctx context.Context, api goAPI, getenv func(string) string, clk Clock) *shell.SecurityBucket {
	sec := shell.SecurityDeps{Interval: intervalEnv(ctx, getenv, "security", "OVERSEER_SECURITY_INTERVAL"), Now: clk.Now, NewTicker: clk.NewTicker}
	if api.base == "" {
		return shell.NewSecurityBucket(sec)
	}
	c, err := probe.New(api.base, securityAllowlist(api.base, getenv))
	if err != nil {
		slog.WarnContext(ctx, "security: cannot build fenced client, degrading to source-down", logging.KeyError, err)
		return shell.NewSecurityBucket(sec)
	}
	sec.Prober = c
	return shell.NewSecurityBucket(sec)
}

func securityAllowlist(base string, getenv func(string) string) []string {
	raw := strings.TrimSpace(getenv("OVERSEER_SECURITY_ALLOWLIST"))
	if raw == "" {
		return []string{base}
	}
	return strings.Split(raw, ",")
}

func costBucket(ctx context.Context, cfg *Config, api goAPI, clk Clock) *shell.CostBucket {
	deps := shell.CostDeps{SpendInterval: cfg.CostSpendInterval, Now: clk.Now, NewTicker: clk.NewTicker}
	if cfg.OCIEnabled {
		deps.ConnectSpend = func() (shell.SpendReader, error) { return oci.NewFromInstancePrincipal(clk.Now) }
	}
	if c := api.client(ctx, "cost: invalid OVERSEER_GOAPI_URL, degrading provider-usage to source-down"); c != nil {
		deps.Usage = c
	}
	return shell.NewCostBucket(deps)
}

func reliabilityBucket(ctx context.Context, api goAPI, getenv func(string) string, clk Clock) *shell.ReliabilityBucket {
	rel := shell.ReliabilityDeps{Now: clk.Now, NewTicker: clk.NewTicker}
	if c := api.client(ctx, "reliability: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		rel.Reader = c
		rel.Checker = c
	}
	rel.Interval = intervalEnv(ctx, getenv, "reliability", "OVERSEER_RELIABILITY_POLL_INTERVAL")
	return shell.NewReliabilityBucket(rel)
}

func intervalEnv(ctx context.Context, getenv func(string) string, bucket, key string) time.Duration {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return 0
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		slog.WarnContext(ctx, bucket+": invalid "+key+", using default", "value", raw)
		return 0
	}
	return d
}

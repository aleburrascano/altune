package env

import (
	"altune/go-api/internal/overseer/internal/adapters/goapi"
	"altune/go-api/internal/overseer/internal/adapters/oci"
	"altune/go-api/internal/overseer/internal/adapters/probe"
	"altune/go-api/internal/overseer/internal/adapters/vmfacts"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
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

func Buckets(ctx context.Context, cfg *Config, getenv func(string) string, tokens domain.TokenSource, clk Clock) []domain.Bucket {
	api := goAPI{base: strings.TrimSpace(getenv("OVERSEER_GOAPI_URL")), tokens: tokens, clk: goapi.Clock{Now: clk.Now, NewTimer: clk.NewTimer}}
	return []domain.Bucket{
		service.NewHeartbeatBucket(service.HeartbeatDeps{Now: clk.Now}),
		service.NewLiveActivityBucket(service.LiveActivityDeps{Source: api.eventStream(ctx, "liveactivity")}),
		service.NewLogsBucket(service.LogsDeps{Source: api.logStream(ctx), MinLevel: getenv("OVERSEER_LOGS_MIN_LEVEL")}),
		service.NewUsageBucket(service.UsageDeps{Source: api.eventStream(ctx, "usage"), Now: clk.Now}),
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
	tokens domain.TokenSource
	clk    goapi.Clock
}

type eventStream interface {
	Run(ctx context.Context) error
	Events() <-chan domain.Event
	Status() domain.Status
	Health() (domain.Status, error)
	Drain() []domain.Event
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
	Records() <-chan domain.LogRecord
	Status() domain.Status
	Health() (domain.Status, error)
	Drain() []domain.LogRecord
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

func backendPerf(ctx context.Context, api goAPI, clk Clock) *service.BackendPerfBucket {
	deps := service.BackendPerfDeps{Now: clk.Now}
	if c := api.client(ctx, "backendperf: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		deps.Reader = c
	}
	return service.NewBackendPerfBucket(deps)
}

func domainQuality(ctx context.Context, api goAPI, clk Clock) *service.DomainQualityBucket {
	deps := service.DomainQualityDeps{Now: clk.Now}
	if c := api.client(ctx, "domainquality: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		deps.Reader = c
		deps.ClientSLI = c
	}
	return service.NewDomainQualityBucket(deps)
}

func postgresBucket(ctx context.Context, api goAPI, clk Clock) *service.PostgresBucket {
	deps := service.PostgresDeps{Now: clk.Now}
	if c := api.client(ctx, "postgres: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		deps.Reader = c
	}
	return service.NewPostgresBucket(deps)
}

func vmStorageBucket(ctx context.Context, getenv func(string) string, clk Clock) *service.VMStorageBucket {
	deps := service.VMStorageDeps{Now: clk.Now, MaxFactsAge: intervalEnv(ctx, getenv, "vmstorage", "OVERSEER_VM_FACTS_MAX_AGE")}
	if path := strings.TrimSpace(getenv("OVERSEER_VM_FACTS_FILE")); path != "" {
		deps.Reader = vmfacts.NewReader(path)
	}
	return service.NewVMStorageBucket(deps)
}

func securityBucket(ctx context.Context, api goAPI, getenv func(string) string, clk Clock) *service.SecurityBucket {
	sec := service.SecurityDeps{Interval: intervalEnv(ctx, getenv, "security", "OVERSEER_SECURITY_INTERVAL"), Now: clk.Now, NewTicker: clk.NewTicker}
	if api.base == "" {
		return service.NewSecurityBucket(sec)
	}
	c, err := probe.New(api.base, securityAllowlist(api.base, getenv))
	if err != nil {
		slog.WarnContext(ctx, "security: cannot build fenced client, degrading to source-down", logging.KeyError, err)
		return service.NewSecurityBucket(sec)
	}
	sec.Prober = c
	return service.NewSecurityBucket(sec)
}

func securityAllowlist(base string, getenv func(string) string) []string {
	raw := strings.TrimSpace(getenv("OVERSEER_SECURITY_ALLOWLIST"))
	if raw == "" {
		return []string{base}
	}
	return strings.Split(raw, ",")
}

func costBucket(ctx context.Context, cfg *Config, api goAPI, clk Clock) *service.CostBucket {
	deps := service.CostDeps{SpendInterval: cfg.CostSpendInterval, Now: clk.Now, NewTicker: clk.NewTicker}
	if cfg.OCIEnabled {
		deps.ConnectSpend = func() (service.SpendReader, error) { return oci.NewFromInstancePrincipal(clk.Now) }
	}
	if c := api.client(ctx, "cost: invalid OVERSEER_GOAPI_URL, degrading provider-usage to source-down"); c != nil {
		deps.Usage = c
	}
	return service.NewCostBucket(deps)
}

func reliabilityBucket(ctx context.Context, api goAPI, getenv func(string) string, clk Clock) *service.ReliabilityBucket {
	rel := service.ReliabilityDeps{Now: clk.Now, NewTicker: clk.NewTicker}
	if c := api.client(ctx, "reliability: invalid OVERSEER_GOAPI_URL, degrading to source-down"); c != nil {
		rel.Reader = c
		rel.Checker = c
	}
	rel.Interval = intervalEnv(ctx, getenv, "reliability", "OVERSEER_RELIABILITY_POLL_INTERVAL")
	return service.NewReliabilityBucket(rel)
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

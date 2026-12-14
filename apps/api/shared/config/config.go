package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	envDefaulted bool

	Env              string `env:"ENV"`
	TelemetryUserKey string `env:"TELEMETRY_USER_KEY"`
	OTLPEndpoint     string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	LogLevel         string `env:"LOG_LEVEL" envDefault:"INFO"`

	TestAuthOptIn bool `env:"TEST_AUTH_ENABLED" envDefault:"false"`

	ProviderReplayOptIn bool   `env:"PROVIDER_REPLAY_ENABLED" envDefault:"false"`
	ProviderReplayDir   string `env:"PROVIDER_REPLAY_DIR"`

	AcquisitionFixtureOptIn bool `env:"ACQUISITION_FIXTURE_ENABLED" envDefault:"false"`

	Host string `env:"HOST" envDefault:"0.0.0.0"`
	Port int    `env:"PORT" envDefault:"8000"`

	CORSOrigins []string `env:"CORS_ORIGINS" envSeparator:"," envDefault:"http://localhost:8081,http://localhost:19006"`

	CurrentErrorCodesMinAppVersion string `env:"CURRENT_ERROR_CODES_MIN_APP_VERSION"`

	DatabaseURL string `env:"DATABASE_URL"`

	Auth authConfig `envPrefix:"AUTH_"`

	DBPoolMaxConns int `env:"DB_POOL_MAX_CONNS" envDefault:"20"`

	AuthURL     string `env:"AUTH_URL"`
	AuthJWTAud  string `env:"AUTH_JWT_AUD" envDefault:"authenticated"`
	AuthJWKSURL string `env:"AUTH_JWKS_URL"`

	RedisURL string `env:"REDIS_URL"`

	RedisPoolSize int `env:"REDIS_POOL_SIZE" envDefault:"50"`

	MusicBrainzUserAgent string `env:"MUSICBRAINZ_USER_AGENT"`
	LastFMAPIKey         string `env:"LASTFM_API_KEY"`
	FanartTVAPIKey       string `env:"FANARTTV_API_KEY"`
	TheAudioDBAPIKey     string `env:"THEAUDIODB_API_KEY"`
	GeniusAccessToken    string `env:"GENIUS_ACCESS_TOKEN"`
	GoogleSheetsAPIKey   string `env:"GOOGLE_SHEETS_API_KEY"`
	TrackerHubSheetID    string `env:"TRACKER_HUB_SHEET_ID" envDefault:"1Z8aANbxXbnUGoZPRvJfWL3gz6jrzPPrwVt3d0c1iJ_4"`

	GeniusUnreleasedMaxPages          int           `env:"GENIUS_UNRELEASED_MAX_PAGES" envDefault:"10"`
	GeniusUnreleasedMaxDetails        int           `env:"GENIUS_UNRELEASED_MAX_DETAILS" envDefault:"500"`
	GeniusUnreleasedDetailConcurrency int           `env:"GENIUS_UNRELEASED_DETAIL_CONCURRENCY" envDefault:"4"`
	GeniusUnreleasedWait              time.Duration `env:"GENIUS_UNRELEASED_WAIT" envDefault:"15s"`
	GeniusUnreleasedJobTimeout        time.Duration `env:"GENIUS_UNRELEASED_JOB_TIMEOUT" envDefault:"10m"`
	GeniusUnreleasedEmptyTTL          time.Duration `env:"GENIUS_UNRELEASED_EMPTY_TTL" envDefault:"1h"`
	GeniusUnreleasedTTL               time.Duration `env:"GENIUS_UNRELEASED_TTL" envDefault:"168h"`
	UnreleasedSource                  string        `env:"UNRELEASED_SOURCE" envDefault:"store"`

	DiscogsToken string `env:"DISCOGS_TOKEN"`

	OCIS3Endpoint  string `env:"OCI_S3_ENDPOINT"`
	OCIS3AccessKey string `env:"OCI_S3_ACCESS_KEY"`
	OCIS3SecretKey string `env:"OCI_S3_SECRET_KEY"`
	OCIS3Bucket    string `env:"OCI_S3_BUCKET"`
	OCIS3Region    string `env:"OCI_S3_REGION"`

	MusicDir        string        `env:"MUSIC_DIR"`
	MusicDirTimeout time.Duration `env:"MUSIC_DIR_TIMEOUT" envDefault:"30s"`

	AudioKeyPrefix string `env:"AUDIO_KEY_PREFIX"`

	FFmpegLocation         string `env:"FFMPEG_LOCATION"`
	YtDLPCookieFile        string `env:"YTDLP_COOKIE_FILE"`
	YtDLPJSRuntime         string `env:"YTDLP_JS_RUNTIME"`
	YtDLPRemoteComponents  string `env:"YTDLP_REMOTE_COMPONENTS"`
	YtDLPPOTokenURL        string `env:"YTDLP_POT_URL"`
	AcquisitionConcurrency int    `env:"ACQUISITION_CONCURRENCY" envDefault:"5"`

	AcquisitionDownloadConcurrency int `env:"ACQUISITION_DOWNLOAD_CONCURRENCY" envDefault:"6"`

	AcquisitionDrainBudgetSeconds int `env:"ACQUISITION_DRAIN_BUDGET_SECONDS" envDefault:"60"`

	BackgroundDrainBudgetSeconds int `env:"BACKGROUND_DRAIN_BUDGET_SECONDS" envDefault:"15"`
	DetachedDrainBudgetSeconds   int `env:"DETACHED_DRAIN_BUDGET_SECONDS" envDefault:"10"`

	AcquisitionUpgradeEnabled     bool `env:"ACQUISITION_UPGRADE_ENABLED" envDefault:"false"`
	AcquisitionUpgradeDryRun      bool `env:"ACQUISITION_UPGRADE_DRY_RUN" envDefault:"false"`
	AcquisitionUpgradePerHour     int  `env:"ACQUISITION_UPGRADE_PER_HOUR" envDefault:"30"`
	AcquisitionUpgradeConcurrency int  `env:"ACQUISITION_UPGRADE_CONCURRENCY" envDefault:"1"`
	AcquisitionUpgradeMaxTries    int  `env:"ACQUISITION_UPGRADE_MAX_TRIES" envDefault:"3"`

	AcquisitionLowBitrateFloorKbps int `env:"ACQUISITION_LOW_BITRATE_FLOOR_KBPS" envDefault:"112"`

	AcquisitionUpgradeVerifyPerHour  int     `env:"ACQUISITION_UPGRADE_VERIFY_PER_HOUR" envDefault:"60"`
	AcquisitionUpgradePreviewAMaxBER float64 `env:"ACQUISITION_UPGRADE_PREVIEW_A_MAX_BER" envDefault:"0.10"`

	AcquisitionUpgradeRetryAfter time.Duration `env:"ACQUISITION_UPGRADE_RETRY_AFTER" envDefault:"24h"`

	AcquisitionSupersededAudioGrace time.Duration `env:"ACQUISITION_SUPERSEDED_AUDIO_GRACE" envDefault:"168h"`

	AcquisitionFileHostPageTimeout  time.Duration `env:"ACQUISITION_FILE_HOST_PAGE_TIMEOUT" envDefault:"10s"`
	AcquisitionDeezerPreviewTimeout time.Duration `env:"ACQUISITION_DEEZER_PREVIEW_TIMEOUT" envDefault:"20s"`

	AcoustIDAPIKey          string        `env:"ACOUSTID_API_KEY"`
	YtMusicEnabled          bool          `env:"YTMUSIC_ENABLED" envDefault:"true"`
	YtmInnerTubeMinInterval time.Duration `env:"YTM_INNERTUBE_MIN_INTERVAL" envDefault:"2s"`
	YtmInnerTubeCooldown    time.Duration `env:"YTM_INNERTUBE_COOLDOWN" envDefault:"10m"`
	YtDLPEnabled            bool          `env:"YTDLP_ENABLED" envDefault:"true"`

	SpotifyEnabled     bool `env:"SPOTIFY_ENABLED" envDefault:"true"`
	SoundCloudEnabled  bool `env:"SOUNDCLOUD_ENABLED" envDefault:"true"`
	AppleMusicEnabled  bool `env:"APPLEMUSIC_ENABLED" envDefault:"true"`
	AmazonMusicEnabled bool `env:"AMAZONMUSIC_ENABLED" envDefault:"true"`

	AudioPrefetchEnabled bool `env:"AUDIO_PREFETCH_ENABLED" envDefault:"true"`

	NowPlayingEnrichmentEnabled bool `env:"PLAYBACK_NOW_PLAYING_ENRICHMENT_ENABLED" envDefault:"true"`

	PlaybackQueueRateEvery time.Duration `env:"PLAYBACK_QUEUE_RATE_EVERY" envDefault:"2s"`
	PlaybackQueueRateBurst int           `env:"PLAYBACK_QUEUE_RATE_BURST" envDefault:"20"`

	PlaybackErasureScanTimeout time.Duration `env:"PLAYBACK_ERASURE_SCAN_TIMEOUT" envDefault:"30s"`

	PlaybackNowPlayingLookupTimeout time.Duration `env:"PLAYBACK_NOW_PLAYING_LOOKUP_TIMEOUT" envDefault:"3s"`

	OverseerPrincipalID string `env:"OVERSEER_PRINCIPAL_ID"`

	PostgresHealthEnabled      bool    `env:"POSTGRES_HEALTH_ENABLED" envDefault:"false"`
	AcquisitionConfidenceFloor float64 `env:"ACQUISITION_CONFIDENCE_FLOOR" envDefault:"0.5"`
	AlertZeroResultThreshold   int     `env:"ALERT_ZERO_RESULT_THRESHOLD" envDefault:"0"`
	AlertWebhookURL            string  `env:"ALERT_WEBHOOK_URL"`
	ResendAPIKey               string  `env:"RESEND_API_KEY"`
	AlertEmailTo               string  `env:"ALERT_EMAIL_TO"`
	IdentityVerifyOnPersist    bool    `env:"IDENTITY_VERIFY_ON_PERSIST" envDefault:"false"`

	DiscoverySearchProviders     []string      `env:"DISCOVERY_SEARCH_PROVIDERS" envSeparator:"," envDefault:"deezer,applemusic,spotify,youtube,soundcloud"`
	DiscoverySearchDeadline      time.Duration `env:"DISCOVERY_SEARCH_DEADLINE" envDefault:"1500ms"`
	DiscoveryProviderCacheTTL    time.Duration `env:"DISCOVERY_PROVIDER_CACHE_TTL" envDefault:"10m"`
	DiscoveryMusicBrainzCacheTTL time.Duration `env:"DISCOVERY_MUSICBRAINZ_CACHE_TTL" envDefault:"6h"`
	DiscoveryFactsTimeout        time.Duration `env:"DISCOVERY_FACTS_TIMEOUT" envDefault:"50ms"`
	DiscoveryFactsWriteTimeout   time.Duration `env:"DISCOVERY_FACTS_WRITE_TIMEOUT" envDefault:"250ms"`
	DiscoveryFactsQueueSize      int           `env:"DISCOVERY_FACTS_QUEUE_SIZE" envDefault:"112"`
	DiscoveryModelReloadInterval time.Duration `env:"DISCOVERY_MODEL_RELOAD_INTERVAL" envDefault:"5m"`
	DiscoveryRefitInterval       time.Duration `env:"DISCOVERY_REFIT_INTERVAL" envDefault:"24h"`
	DiscoveryRefitMaxTaps        int           `env:"DISCOVERY_REFIT_MAX_TAPS" envDefault:"1000"`
	DiscoveryRefitBusyPause      time.Duration `env:"DISCOVERY_REFIT_BUSY_PAUSE" envDefault:"5s"`
	DiscoveryRefitBusyAttempts   int           `env:"DISCOVERY_REFIT_BUSY_ATTEMPTS" envDefault:"6"`

	SSEMaxConns int `env:"SSE_MAX_CONNS" envDefault:"2048"`

	BackgroundMaxInFlight int `env:"BACKGROUND_MAX_IN_FLIGHT" envDefault:"64"`

	AcquisitionPaused bool     `env:"ACQUISITION_PAUSED" envDefault:"false"`
	DisabledJobs      []string `env:"DISABLED_JOBS" envSeparator:","`
}

const defaultYtDLPRemoteComponents = "ejs:github"

func Load() (*Config, error) {
	_ = godotenv.Load(".env.development")

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if _, set := os.LookupEnv("YTDLP_REMOTE_COMPONENTS"); !set {
		cfg.YtDLPRemoteComponents = defaultYtDLPRemoteComponents
	}
	cfg.normalize()
	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}
	return cfg, nil
}

func (c *Config) normalize() {
	if c.Env == "" {
		c.Env = "development"
		c.envDefaulted = true
	}
	c.AuthJWTAud = strings.TrimSpace(c.AuthJWTAud)
	c.AlertWebhookURL = strings.TrimSpace(c.AlertWebhookURL)
	c.ResendAPIKey = strings.TrimSpace(c.ResendAPIKey)
	c.AlertEmailTo = strings.TrimSpace(c.AlertEmailTo)
	for i, origin := range c.CORSOrigins {
		c.CORSOrigins[i] = strings.TrimSpace(origin)
	}
	c.DisabledJobs = trimNonEmpty(c.DisabledJobs)
	c.DiscoverySearchProviders = trimNonEmpty(c.DiscoverySearchProviders)
	for i, name := range c.DiscoverySearchProviders {
		c.DiscoverySearchProviders[i] = strings.ToLower(name)
	}
}

func trimNonEmpty(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (c Config) LogValue() slog.Value {
	caps := c.Capabilities()
	return slog.GroupValue(
		slog.String("env", c.Env),
		slog.String("host", c.Host),
		slog.Int("port", c.Port),
		slog.Bool("has_database", c.DatabaseURL != ""),
		slog.Int("db_pool_max_conns", c.DBPoolMaxConns),
		slog.Bool("has_redis", caps.HasRedis()),
		slog.Int("redis_pool_size", c.RedisPoolSize),
		slog.Bool("has_oci_s3", caps.HasOCIS3()),
		slog.Bool("has_lastfm", caps.HasLastFM()),
		slog.Bool("has_musicbrainz", caps.HasMusicBrainz()),
		slog.Bool("has_fanarttv", caps.HasFanartTV()),
		slog.Bool("has_genius", caps.HasGenius()),
		slog.Bool("has_trackers", caps.HasTrackers()),
		slog.Bool("has_discogs", caps.HasDiscogs()),
		slog.Bool("has_spotify", caps.HasSpotify()),
		slog.Bool("has_soundcloud", caps.HasSoundCloud()),
		slog.Bool("has_applemusic", caps.HasAppleMusic()),
		slog.Bool("has_amazonmusic", caps.HasAmazonMusic()),
		slog.Bool("has_ytmusic", caps.HasYouTubeMusic()),
		slog.Bool("has_now_playing_enrichment", caps.HasNowPlayingEnrichment()),
		slog.Bool("has_alert_email", caps.HasAlertEmail()),
		slog.Bool("has_telemetry_export", caps.HasTelemetryExport()),
		slog.String("audio_key_prefix", c.AudioKeyPrefix),
	)
}

func (c *Config) Capabilities() capabilities {
	return capabilities{cfg: c}
}

func (c *Config) Environment() environment {
	return environment{cfg: c}
}

package config

import (
	"altune/api/shared/config/internal/adapters/dirprobe"
	"altune/api/shared/database"
	"altune/api/shared/redis"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

var startupChecks = []func(*Config) error{
	validateTokenVerification,
	validateTuning,
	validateSilentDefaults,
	validateCORSOrigins,
	validateOverseerPrincipal,
	validateAudioKeyPrefix,
	validateTransportSecurity,
	validateAcoustIDKey,
	validateAlerting,
	validateDiscoverySearch,
	validateUnreleasedSource,
	validateRedis,
	validateAuth,
}

func validate(c *Config) error {
	for _, check := range startupChecks {
		if err := check(c); err != nil {
			return err
		}
	}
	return nil
}

func validateUnreleasedSource(c *Config) error {
	if c.UnreleasedSource != "store" && c.UnreleasedSource != "cache" {
		return fmt.Errorf("UNRELEASED_SOURCE must be store or cache, got %q", c.UnreleasedSource)
	}
	return nil
}

var discoverySearchProviderNames = []string{
	"deezer", "applemusic", "musicbrainz", "soundcloud", "youtube", "amazonmusic", "spotify",
}

func validateDiscoverySearch(c *Config) error {
	if c.DiscoverySearchDeadline < 0 {
		return fmt.Errorf("DISCOVERY_SEARCH_DEADLINE must not be negative, got %s", c.DiscoverySearchDeadline)
	}
	for key, ttl := range map[string]time.Duration{
		"DISCOVERY_PROVIDER_CACHE_TTL":    c.DiscoveryProviderCacheTTL,
		"DISCOVERY_MUSICBRAINZ_CACHE_TTL": c.DiscoveryMusicBrainzCacheTTL,
		"DISCOVERY_FACTS_TIMEOUT":         c.DiscoveryFactsTimeout,
		"DISCOVERY_FACTS_WRITE_TIMEOUT":   c.DiscoveryFactsWriteTimeout,
		"DISCOVERY_MODEL_RELOAD_INTERVAL": c.DiscoveryModelReloadInterval,
		"DISCOVERY_CAPTURE_INTERVAL":      c.DiscoveryCaptureInterval,
		"SEARCH_STORE_FILL_INTERVAL":      c.SearchStoreFillInterval,
		"SEARCH_STORE_READ_TIMEOUT":       c.SearchStoreReadTimeout,
		"SEARCH_STORE_WRITE_TIMEOUT":      c.SearchStoreWriteTimeout,
	} {
		if ttl <= 0 {
			return fmt.Errorf("%s must be positive, got %s", key, ttl)
		}
	}
	if c.DiscoveryFactsQueueSize <= 0 {
		return fmt.Errorf("DISCOVERY_FACTS_QUEUE_SIZE must be positive, got %d", c.DiscoveryFactsQueueSize)
	}
	return validateDiscoverySearchProviders(c)
}

func validateDiscoverySearchProviders(c *Config) error {
	for _, name := range c.DiscoverySearchProviders {
		if !slices.Contains(discoverySearchProviderNames, name) {
			return fmt.Errorf("DISCOVERY_SEARCH_PROVIDERS: unknown provider %q (known: %s)",
				name, strings.Join(discoverySearchProviderNames, ", "))
		}
	}
	return nil
}

func validateAlerting(c *Config) error {
	if c.AlertZeroResultThreshold < 0 {
		return fmt.Errorf("ALERT_ZERO_RESULT_THRESHOLD must be >= 0, got %d", c.AlertZeroResultThreshold)
	}
	if err := validateAlertEmail(c); err != nil {
		return err
	}
	if c.AlertWebhookURL == "" {
		return nil
	}
	if c.Capabilities().HasAlertEmail() {
		return errors.New("ALERT_WEBHOOK_URL and RESEND_API_KEY with ALERT_EMAIL_TO are both set: alerts go to one channel, so unset one")
	}
	return validateSecureURL("ALERT_WEBHOOK_URL", c.AlertWebhookURL)
}

var alertEmailPattern = regexp.MustCompile(`^[^@\s,;<>]+@[^@\s,;<>]+\.[^@\s,;<>]+$`)

func validateAlertEmail(c *Config) error {
	if c.ResendAPIKey != "" && c.AlertEmailTo == "" {
		return errors.New("ALERT_EMAIL_TO must be set when RESEND_API_KEY is set")
	}
	if c.AlertEmailTo == "" {
		return nil
	}
	if c.ResendAPIKey == "" {
		return errors.New("RESEND_API_KEY must be set when ALERT_EMAIL_TO is set")
	}
	if !alertEmailPattern.MatchString(c.AlertEmailTo) {
		return fmt.Errorf("ALERT_EMAIL_TO must be one email address, got %q", c.AlertEmailTo)
	}
	return nil
}

func validateTransportSecurity(c *Config) error {
	if c.Environment().isKnownNonProductionEnv() {
		return nil
	}
	if err := validateDatabaseTLS(c.DatabaseURL); err != nil {
		return err
	}
	return validateObjectStorageEndpoint(c.OCIS3Endpoint)
}

func validateAcoustIDKey(c *Config) error {
	if c.Environment().IsDevelopment() || strings.TrimSpace(c.AcoustIDAPIKey) != "" {
		return nil
	}
	return errors.New("ACOUSTID_API_KEY must be set unless ENV is development, so every download is checked against its fingerprint")
}

func validateDatabaseTLS(databaseURL string) error {
	if databaseURL == "" {
		return nil
	}
	endpoint, err := database.ParseEndpoint(databaseURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL is malformed: %w", err)
	}
	if isLoopbackHost(endpoint.Host) {
		return nil
	}
	if !endpoint.RequiresTLS {
		return errors.New("DATABASE_URL must require TLS unless ENV is development, test or staging (use sslmode=require, verify-ca or verify-full)")
	}
	if endpoint.FallsBackToPlaintext {
		return errors.New("DATABASE_URL must not fall back to plaintext unless ENV is development, test or staging (use sslmode=require, verify-ca or verify-full)")
	}
	return nil
}

func validateObjectStorageEndpoint(endpoint string) error {
	if !strings.HasPrefix(strings.ToLower(endpoint), "http://") {
		return nil
	}
	return validateSecureURL("OCI_S3_ENDPOINT", endpoint)
}

var audioKeyPrefixPattern = regexp.MustCompile(`^[a-z0-9-]+/$`)

func validateAudioKeyPrefix(c *Config) error {
	if c.AudioKeyPrefix == "" {
		return nil
	}
	if !c.Environment().isKnownNonProductionEnv() {
		return fmt.Errorf("AUDIO_KEY_PREFIX may be set only when ENV is development, test or staging, got ENV=%q and prefix %q", c.Env, c.AudioKeyPrefix)
	}
	if !audioKeyPrefixPattern.MatchString(c.AudioKeyPrefix) {
		return fmt.Errorf("AUDIO_KEY_PREFIX must match %s, got %q", audioKeyPrefixPattern.String(), c.AudioKeyPrefix)
	}
	return nil
}

const (
	maxAcquisitionUpgradePerHour    = 3600
	minAcquisitionUpgradeRetryAfter = time.Minute
	maxAcquisitionUpgradeRetryAfter = 30 * 24 * time.Hour
)

func validateAcquisitionUpgrade(c *Config) error {
	if c.AcquisitionUpgradePerHour < 1 || c.AcquisitionUpgradePerHour > maxAcquisitionUpgradePerHour {
		return fmt.Errorf("ACQUISITION_UPGRADE_PER_HOUR must be between 1 and %d, got %d", maxAcquisitionUpgradePerHour, c.AcquisitionUpgradePerHour)
	}
	if c.AcquisitionUpgradeVerifyPerHour < 1 || c.AcquisitionUpgradeVerifyPerHour > maxAcquisitionUpgradePerHour {
		return fmt.Errorf("ACQUISITION_UPGRADE_VERIFY_PER_HOUR must be between 1 and %d, got %d", maxAcquisitionUpgradePerHour, c.AcquisitionUpgradeVerifyPerHour)
	}
	if c.AcquisitionUpgradePreviewAMaxBER <= 0 || c.AcquisitionUpgradePreviewAMaxBER >= 1 {
		return fmt.Errorf("ACQUISITION_UPGRADE_PREVIEW_A_MAX_BER must be between 0 and 1 exclusive, got %g", c.AcquisitionUpgradePreviewAMaxBER)
	}
	if c.AcquisitionUpgradeConcurrency < 1 {
		return fmt.Errorf("ACQUISITION_UPGRADE_CONCURRENCY must be >= 1, got %d", c.AcquisitionUpgradeConcurrency)
	}
	if c.AcquisitionUpgradeMaxTries < 1 {
		return fmt.Errorf("ACQUISITION_UPGRADE_MAX_TRIES must be >= 1, got %d", c.AcquisitionUpgradeMaxTries)
	}
	if c.AcquisitionLowBitrateFloorKbps < 0 {
		return fmt.Errorf("ACQUISITION_LOW_BITRATE_FLOOR_KBPS must be >= 0, got %d", c.AcquisitionLowBitrateFloorKbps)
	}
	if c.AcquisitionUpgradeRetryAfter < minAcquisitionUpgradeRetryAfter || c.AcquisitionUpgradeRetryAfter > maxAcquisitionUpgradeRetryAfter {
		return fmt.Errorf("ACQUISITION_UPGRADE_RETRY_AFTER must be between %s and %s, got %s",
			minAcquisitionUpgradeRetryAfter, maxAcquisitionUpgradeRetryAfter, c.AcquisitionUpgradeRetryAfter)
	}
	if c.AcquisitionSupersededAudioGrace < 0 {
		return fmt.Errorf("ACQUISITION_SUPERSEDED_AUDIO_GRACE must not be negative, got %s", c.AcquisitionSupersededAudioGrace)
	}
	return nil
}

func validateRedis(c *Config) error {
	if c.RedisURL == "" {
		return nil
	}
	if err := redis.ValidateURL(c.RedisURL); err != nil {
		return fmt.Errorf("REDIS_URL is malformed: %w", err)
	}
	return nil
}

func validateTuning(c *Config) error {
	for _, check := range []func(*Config) error{
		validateMusicBrainzUserAgent,
		validateConcurrencyAndDrain,
		validateAcquisitionUpgrade,
		validatePlaybackAndFetchTimeouts,
		validateAudioSources,
		validateCookieFile,
		validateYtDLPRuntime,
		validateFractions,
		validateTrackers,
		validateGeniusUnreleased,
	} {
		if err := check(c); err != nil {
			return err
		}
	}
	return nil
}

func validateMusicBrainzUserAgent(c *Config) error {
	agent := c.MusicBrainzUserAgent
	if agent == "" && !c.Environment().isKnownNonProductionEnv() {
		return fmt.Errorf("MUSICBRAINZ_USER_AGENT must be set unless ENV is development, test or staging, got ENV=%q", c.Env)
	}
	if agent != "" && !strings.Contains(agent, "@") && !strings.Contains(strings.ToLower(agent), "http") {
		return fmt.Errorf("MUSICBRAINZ_USER_AGENT must contain a contact form URL or email")
	}
	return nil
}

func validateConcurrencyAndDrain(c *Config) error {
	if c.AcquisitionConcurrency < 1 {
		return fmt.Errorf("ACQUISITION_CONCURRENCY must be >= 1, got %d", c.AcquisitionConcurrency)
	}
	if c.BackgroundMaxInFlight < 1 {
		return fmt.Errorf("BACKGROUND_MAX_IN_FLIGHT must be >= 1, got %d", c.BackgroundMaxInFlight)
	}
	if c.AcquisitionDownloadConcurrency < 1 {
		return fmt.Errorf("ACQUISITION_DOWNLOAD_CONCURRENCY must be >= 1, got %d", c.AcquisitionDownloadConcurrency)
	}
	if c.AcquisitionDrainBudgetSeconds < 1 {
		return fmt.Errorf("ACQUISITION_DRAIN_BUDGET_SECONDS must be >= 1, got %d", c.AcquisitionDrainBudgetSeconds)
	}
	if c.BackgroundDrainBudgetSeconds < 1 {
		return fmt.Errorf("BACKGROUND_DRAIN_BUDGET_SECONDS must be >= 1, got %d", c.BackgroundDrainBudgetSeconds)
	}
	if c.DetachedDrainBudgetSeconds < 1 {
		return fmt.Errorf("DETACHED_DRAIN_BUDGET_SECONDS must be >= 1, got %d", c.DetachedDrainBudgetSeconds)
	}
	return nil
}

func validatePlaybackAndFetchTimeouts(c *Config) error {
	if c.PlaybackQueueRateEvery <= 0 {
		return fmt.Errorf("PLAYBACK_QUEUE_RATE_EVERY must be > 0, got %s", c.PlaybackQueueRateEvery)
	}
	if c.PlaybackQueueRateBurst < 1 {
		return fmt.Errorf("PLAYBACK_QUEUE_RATE_BURST must be >= 1, got %d", c.PlaybackQueueRateBurst)
	}
	if c.PlaybackErasureScanTimeout <= 0 {
		return fmt.Errorf("PLAYBACK_ERASURE_SCAN_TIMEOUT must be > 0, got %s", c.PlaybackErasureScanTimeout)
	}
	if c.PlaybackNowPlayingLookupTimeout <= 0 {
		return fmt.Errorf("PLAYBACK_NOW_PLAYING_LOOKUP_TIMEOUT must be > 0, got %s", c.PlaybackNowPlayingLookupTimeout)
	}
	if c.AcquisitionFileHostPageTimeout <= 0 {
		return fmt.Errorf("ACQUISITION_FILE_HOST_PAGE_TIMEOUT must be > 0, got %s", c.AcquisitionFileHostPageTimeout)
	}
	if c.AcquisitionDeezerPreviewTimeout <= 0 {
		return fmt.Errorf("ACQUISITION_DEEZER_PREVIEW_TIMEOUT must be > 0, got %s", c.AcquisitionDeezerPreviewTimeout)
	}
	if c.MusicDirTimeout <= 0 {
		return fmt.Errorf("MUSIC_DIR_TIMEOUT must be > 0, got %s", c.MusicDirTimeout)
	}
	return nil
}

func validateFractions(c *Config) error {
	if !isUnitFraction(c.AcquisitionConfidenceFloor) {
		return fmt.Errorf("ACQUISITION_CONFIDENCE_FLOOR must be between 0 and 1, got %v", c.AcquisitionConfidenceFloor)
	}
	return nil
}

func validateTrackers(c *Config) error {
	if c.Capabilities().HasTrackers() && strings.TrimSpace(c.TrackerHubSheetID) == "" {
		return errors.New("TRACKER_HUB_SHEET_ID must be set when GOOGLE_SHEETS_API_KEY is set")
	}
	return nil
}

func validateGeniusUnreleased(c *Config) error {
	if c.GeniusUnreleasedMaxPages < 1 {
		return fmt.Errorf("GENIUS_UNRELEASED_MAX_PAGES must be >= 1, got %d", c.GeniusUnreleasedMaxPages)
	}
	if c.GeniusUnreleasedMaxDetails < 0 {
		return fmt.Errorf("GENIUS_UNRELEASED_MAX_DETAILS must not be negative, got %d", c.GeniusUnreleasedMaxDetails)
	}
	if c.GeniusUnreleasedDetailConcurrency < 1 {
		return fmt.Errorf("GENIUS_UNRELEASED_DETAIL_CONCURRENCY must be >= 1, got %d", c.GeniusUnreleasedDetailConcurrency)
	}
	if c.GeniusUnreleasedWait <= 0 {
		return fmt.Errorf("GENIUS_UNRELEASED_WAIT must be > 0, got %s", c.GeniusUnreleasedWait)
	}
	if c.GeniusUnreleasedJobTimeout <= 0 {
		return fmt.Errorf("GENIUS_UNRELEASED_JOB_TIMEOUT must be > 0, got %s", c.GeniusUnreleasedJobTimeout)
	}
	if c.GeniusUnreleasedTTL <= 0 {
		return fmt.Errorf("GENIUS_UNRELEASED_TTL must be > 0, got %s", c.GeniusUnreleasedTTL)
	}
	if c.GeniusUnreleasedEmptyTTL <= 0 {
		return fmt.Errorf("GENIUS_UNRELEASED_EMPTY_TTL must be > 0, got %s", c.GeniusUnreleasedEmptyTTL)
	}
	return nil
}

func validateAudioSources(c *Config) error {
	if c.YtMusicEnabled || c.YtDLPEnabled {
		return nil
	}
	if c.Environment().AcquisitionFixtureEnabled() || c.AcquisitionPaused {
		return nil
	}
	return errors.New("no audio source enabled: enable YTMUSIC_ENABLED or YTDLP_ENABLED (or set ACQUISITION_PAUSED=true)")
}

func validateCookieFile(c *Config) error {
	if c.YtDLPCookieFile == "" {
		return nil
	}
	if err := dirprobe.Readable(c.YtDLPCookieFile); err != nil {
		return fmt.Errorf("YTDLP_COOKIE_FILE is not readable: %w", err)
	}
	return nil
}

var allowedJSRuntimes = map[string]bool{"node": true, "deno": true}

var potURLPattern = regexp.MustCompile(`^https?://[A-Za-z0-9.-]+(:\d+)?/?$`)

var remoteComponentsPattern = regexp.MustCompile(`^[A-Za-z0-9_.:@/-]+(,[A-Za-z0-9_.:@/-]+)*$`)

func validateYtDLPRuntime(c *Config) error {
	if c.YtDLPJSRuntime != "" && !allowedJSRuntimes[c.YtDLPJSRuntime] {
		return fmt.Errorf("YTDLP_JS_RUNTIME must be one of node, deno (or empty), got %q", c.YtDLPJSRuntime)
	}
	if c.YtDLPRemoteComponents != "" && !remoteComponentsPattern.MatchString(c.YtDLPRemoteComponents) {
		return fmt.Errorf("YTDLP_REMOTE_COMPONENTS must be a comma-separated list of component names (or empty), got %q", c.YtDLPRemoteComponents)
	}
	if c.YtDLPPOTokenURL != "" && !potURLPattern.MatchString(c.YtDLPPOTokenURL) {
		return fmt.Errorf("YTDLP_POT_URL must be an http(s) URL (or empty), got %q", c.YtDLPPOTokenURL)
	}
	return nil
}

var knownLogLevels = map[string]bool{"DEBUG": true, "INFO": true, "WARN": true, "WARNING": true, "ERROR": true}

func validateSilentDefaults(c *Config) error {
	for _, p := range []struct {
		name  string
		value int
	}{
		{"DB_POOL_MAX_CONNS", c.DBPoolMaxConns},
		{"SSE_MAX_CONNS", c.SSEMaxConns},
		{"REDIS_POOL_SIZE", c.RedisPoolSize},
	} {
		if p.value < 1 {
			return fmt.Errorf("%s must be >= 1, got %d", p.name, p.value)
		}
	}
	if !knownLogLevels[strings.ToUpper(c.LogLevel)] {
		return fmt.Errorf("LOG_LEVEL must be one of DEBUG, INFO, WARN, WARNING, ERROR, got %q", c.LogLevel)
	}
	if c.ProviderReplayOptIn && c.ProviderReplayDir == "" {
		return errors.New("PROVIDER_REPLAY_DIR must be set when PROVIDER_REPLAY_ENABLED=true")
	}
	return nil
}

func isUnitFraction(v float64) bool {
	return v >= 0 && v <= 1
}

func validateCORSOrigins(c *Config) error {
	for _, origin := range c.CORSOrigins {
		if err := validateCORSOrigin(origin); err != nil {
			return err
		}
	}
	return nil
}

func validateCORSOrigin(origin string) error {
	u, err := parseAbsoluteURL("CORS_ORIGINS", origin)
	if err != nil {
		return err
	}
	if !isBareOrigin(u) {
		return fmt.Errorf("CORS_ORIGINS entries must be scheme://host[:port] with nothing after the host, got %q", origin)
	}
	return nil
}

func isBareOrigin(u *url.URL) bool {
	return u.Path == "" && u.RawQuery == "" && u.Fragment == "" && u.User == nil
}

func validateOverseerPrincipal(c *Config) error {
	id, err := canonicalUserID("OVERSEER_PRINCIPAL_ID", c.OverseerPrincipalID)
	if err != nil {
		return err
	}
	c.OverseerPrincipalID = id
	return nil
}

func canonicalUserID(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("%s must be a valid UUID, got %q", field, trimmed)
	}
	return id.String(), nil
}

func parseAbsoluteURL(field, value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%s must be a valid URL, got %q", field, value)
	}
	return u, nil
}

func validateTokenVerification(c *Config) error {
	if c.AuthJWKSURL == "" {
		return fmt.Errorf("AUTH_JWKS_URL must be set (HS256 mode is not supported)")
	}
	if err := validateSecureURL("AUTH_JWKS_URL", c.AuthJWKSURL); err != nil {
		return err
	}
	if c.AuthURL == "" {
		return fmt.Errorf("AUTH_URL must be set (the JWT issuer is derived from it)")
	}
	if err := validateSecureURL("AUTH_URL", c.AuthURL); err != nil {
		return err
	}
	if c.AuthJWTAud == "" {
		return fmt.Errorf("AUTH_JWT_AUD must not be blank (every token would be rejected as claim_invalid_aud)")
	}
	return nil
}

func validateSecureURL(field, value string) error {
	u, err := parseAbsoluteURL(field, value)
	if err != nil {
		return err
	}
	if u.Scheme == "https" || (u.Scheme == "http" && isLoopbackHost(u.Hostname())) {
		return nil
	}
	return fmt.Errorf("%s must use https (plain http is allowed only for loopback hosts), got scheme %q host %q",
		field, u.Scheme, u.Hostname())
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

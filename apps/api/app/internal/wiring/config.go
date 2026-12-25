package wiring

import (
	"altune/api/auth"
	"altune/api/download"
	"altune/api/library"
	"altune/api/platform/monitoring"
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"context"
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
)

const (
	searchProviderTimeout = 10 * time.Second
	searchChartTimeout    = 15 * time.Second
	searchCacheOpsName    = "discovery_cache_ops"
)

func searchBaseDeps(ctx context.Context, cfg *config.Config, transport http.RoundTripper, metrics *telemetry.Registry) search.Deps {
	return search.Deps{
		Shutdown:         ctx.Done(),
		Logger:           slog.Default(),
		Transport:        transport,
		CatalogTransport: outbound.NewGuardedTransport(),
		ProviderTimeout:  searchProviderTimeout,
		ChartTimeout:     searchChartTimeout,
		CacheOps:         metrics.LabeledCounter(searchCacheOpsName),
		Providers:        searchProviderSettings(cfg),
		Search:           searchSettings(cfg),
		RateLimits:       search.DefaultDiscoveryRateLimits,
		Unreleased:       search.UnreleasedSettings{ServeFromCache: cfg.UnreleasedSource == "cache", Tuning: searchUnreleasedConfig(cfg)},
	}
}

func authRateLimit(r config.Rate) httpserver.RateLimit {
	return httpserver.RateLimit{Every: r.Window / time.Duration(max(1, r.Count)), Burst: r.Count}
}

func AuthSettings(cfg *config.Config) auth.Settings {
	a := cfg.Auth
	return auth.Settings{
		Service: auth.ServiceConfig{
			Issuer:            a.JWTIssuer,
			Audience:          auth.Audience(a.JWTAud),
			AccessTTL:         a.JWTExp,
			DefaultRole:       auth.Role(a.DefaultRole),
			SiteURL:           a.SiteURL,
			ExternalURL:       a.ExternalURL,
			RedirectAllowList: a.RedirectAllowList,
			SignupEnabled:     a.SignupEnabled,
			Autoconfirm:       a.MailerAutoconfirm,
			OTPTTL:            a.OTPExp,
			EmailMinInterval:  a.EmailMinInterval,
			FlowLifetime:      a.FlowLifetime,
			RefreshReuse:      a.RefreshReuseInterval,
			SessionInactivity: a.SessionInactivityTimeout,
			SessionTimebox:    a.SessionTimebox,
			PasswordMinLength: a.PasswordMinLength,
			PasswordRequired:  a.PasswordRequiredChars,
		},
		JWTKeys:   a.JWTKeys,
		JWTSecret: a.JWTSecret,
		Google:    auth.GoogleSettings{ClientID: a.GoogleClientID, ClientSecret: a.GoogleSecret, RedirectURI: a.GoogleRedirectURI},
		Mail: auth.MailSettings{
			Host: a.SMTPHost, Port: a.SMTPPort, User: a.SMTPUser, Pass: a.SMTPPass,
			From: a.SMTPAdminEmail, SenderName: a.SMTPSenderName, Timeout: a.ExternalTimeout,
		},
		Limits: auth.Limits{
			SignIn: authRateLimit(a.RateSignIn), SignUp: authRateLimit(a.RateSignUp), Reset: authRateLimit(a.RateReset),
			Verify: authRateLimit(a.RateVerify),
		},
		ExternalTimeout: a.ExternalTimeout,
	}
}

func AudioStoreSettings(cfg *config.Config) library.AudioStoreSettings {
	return library.AudioStoreSettings{
		OCIS3Endpoint:   cfg.OCIS3Endpoint,
		OCIS3AccessKey:  cfg.OCIS3AccessKey,
		OCIS3SecretKey:  cfg.OCIS3SecretKey,
		OCIS3Bucket:     cfg.OCIS3Bucket,
		OCIS3Region:     cfg.OCIS3Region,
		MusicDir:        cfg.MusicDir,
		MusicDirTimeout: cfg.MusicDirTimeout,
		AudioKeyPrefix:  cfg.AudioKeyPrefix,
	}
}

func DownloadSettings(cfg *config.Config) download.Settings {
	return download.Settings{
		Env:                              cfg.Env,
		AudioKeyPrefix:                   cfg.AudioKeyPrefix,
		FFmpegLocation:                   cfg.FFmpegLocation,
		YtDLPCookieFile:                  cfg.YtDLPCookieFile,
		YtDLPJSRuntime:                   cfg.YtDLPJSRuntime,
		YtDLPRemoteComponents:            cfg.YtDLPRemoteComponents,
		YtDLPPOTokenURL:                  cfg.YtDLPPOTokenURL,
		YtDLPEnabled:                     cfg.YtDLPEnabled,
		YtMusicEnabled:                   cfg.YtMusicEnabled,
		YtmInnerTubeMinInterval:          cfg.YtmInnerTubeMinInterval,
		YtmInnerTubeCooldown:             cfg.YtmInnerTubeCooldown,
		AcoustIDAPIKey:                   cfg.AcoustIDAPIKey,
		AcquisitionPaused:                cfg.AcquisitionPaused,
		AcquisitionConcurrency:           cfg.AcquisitionConcurrency,
		AcquisitionDownloadConcurrency:   cfg.AcquisitionDownloadConcurrency,
		AcquisitionDrainBudgetSeconds:    cfg.AcquisitionDrainBudgetSeconds,
		AcquisitionConfidenceFloor:       cfg.AcquisitionConfidenceFloor,
		AcquisitionSupersededAudioGrace:  cfg.AcquisitionSupersededAudioGrace,
		AcquisitionFileHostPageTimeout:   cfg.AcquisitionFileHostPageTimeout,
		AcquisitionDeezerPreviewTimeout:  cfg.AcquisitionDeezerPreviewTimeout,
		AcquisitionLowBitrateFloorKbps:   cfg.AcquisitionLowBitrateFloorKbps,
		AcquisitionUpgradeConcurrency:    cfg.AcquisitionUpgradeConcurrency,
		AcquisitionUpgradeMaxTries:       cfg.AcquisitionUpgradeMaxTries,
		AcquisitionUpgradePerHour:        cfg.AcquisitionUpgradePerHour,
		AcquisitionUpgradeVerifyPerHour:  cfg.AcquisitionUpgradeVerifyPerHour,
		AcquisitionUpgradePreviewAMaxBER: cfg.AcquisitionUpgradePreviewAMaxBER,
		AcquisitionUpgradeRetryAfter:     cfg.AcquisitionUpgradeRetryAfter,
	}
}

func searchProviderSettings(cfg *config.Config) search.ProviderSettings {
	return search.ProviderSettings{
		MusicBrainzUserAgent: cfg.MusicBrainzUserAgent,
		MusicBrainzToken:     cfg.MusicBrainzToken,
		DiscogsToken:         cfg.DiscogsToken,
		FanartTVAPIKey:       cfg.FanartTVAPIKey,
		GeniusAccessToken:    cfg.GeniusAccessToken,
		TheAudioDBAPIKey:     cfg.TheAudioDBAPIKey,
		GoogleSheetsAPIKey:   cfg.GoogleSheetsAPIKey,
		TrackerHubSheetID:    cfg.TrackerHubSheetID,
	}
}

func searchSettings(cfg *config.Config) search.SearchSettings {
	return search.SearchSettings{
		Deadline:          cfg.DiscoverySearchDeadline,
		ProviderCacheTTL:  cfg.DiscoveryProviderCacheTTL,
		FactsTimeout:      cfg.DiscoveryFactsTimeout,
		FactsWriteTimeout: cfg.DiscoveryFactsWriteTimeout,
		FactsQueueSize:    cfg.DiscoveryFactsQueueSize,
		ModelReload:       cfg.DiscoveryModelReloadInterval,
		StoreRead:         cfg.SearchStoreReadTimeout,
		StoreWrite:        cfg.SearchStoreWriteTimeout,
	}
}

func searchUnreleasedConfig(cfg *config.Config) search.UnreleasedConfig {
	return search.UnreleasedConfig{
		MaxPages:          cfg.GeniusUnreleasedMaxPages,
		MaxDetails:        cfg.GeniusUnreleasedMaxDetails,
		DetailConcurrency: cfg.GeniusUnreleasedDetailConcurrency,
		TTL:               cfg.GeniusUnreleasedTTL,
		EmptyTTL:          cfg.GeniusUnreleasedEmptyTTL,
		Wait:              cfg.GeniusUnreleasedWait,
		JobTimeout:        cfg.GeniusUnreleasedJobTimeout,
	}
}

func clientEventSink(cfg *config.Config) search.ClientEventSink {
	if !cfg.Capabilities().HasTelemetryExport() {
		return search.NoClientEvents{}
	}
	return telemetry.NewClientEvents(clock.Now, cfg.TelemetryUserKey, otel.GetLoggerProvider().Logger(telemetry.ScopeName))
}

func alertNotifierSettings(cfg *config.Config) monitoring.NotifierSettings {
	return monitoring.NotifierSettings{
		ResendAPIKey: cfg.ResendAPIKey,
		EmailTo:      cfg.AlertEmailTo,
		WebhookURL:   cfg.AlertWebhookURL,
	}
}

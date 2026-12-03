package config

import "strings"

type capabilities struct{ cfg *Config }

func (c *Config) Capabilities() capabilities {
	return capabilities{cfg: c}
}

func (c *Config) HasOCIS3() bool {
	return c.Capabilities().HasOCIS3()
}

func (k capabilities) normalizedEnv() string {
	return strings.ToLower(strings.TrimSpace(k.cfg.Env))
}

var knownNonProductionEnvs = map[string]bool{
	"development": true,
	"test":        true,
	"staging":     true,
}

func (k capabilities) isKnownNonProductionEnv() bool {
	return knownNonProductionEnvs[k.normalizedEnv()]
}

func (k capabilities) IsDevelopment() bool {
	return k.normalizedEnv() == "development"
}

var nonProdHookEnvs = map[string]bool{
	"development": true,
	"test":        true,
}

func (k capabilities) TestAuthEnabled() bool {
	if !k.cfg.TestAuthOptIn || k.cfg.envDefaulted {
		return false
	}
	return nonProdHookEnvs[k.normalizedEnv()]
}

func (k capabilities) ProviderReplayEnabled() bool {
	if !k.cfg.ProviderReplayOptIn || k.cfg.ProviderReplayDir == "" {
		return false
	}
	return nonProdHookEnvs[k.normalizedEnv()]
}

func (k capabilities) AcquisitionFixtureEnabled() bool {
	if !k.cfg.AcquisitionFixtureOptIn && !k.ProviderReplayEnabled() {
		return false
	}
	return nonProdHookEnvs[k.normalizedEnv()]
}

func (k capabilities) HasOCIS3() bool {
	c := k.cfg
	return c.OCIS3Endpoint != "" && c.OCIS3AccessKey != "" && c.OCIS3SecretKey != "" && c.OCIS3Bucket != ""
}

func (k capabilities) HasRedis() bool {
	return k.cfg.RedisURL != ""
}

func (k capabilities) HasLastFM() bool {
	return k.cfg.LastFMAPIKey != ""
}

func (k capabilities) HasFanartTV() bool {
	return k.cfg.FanartTVAPIKey != ""
}

func (k capabilities) HasTheAudioDB() bool {
	return k.cfg.TheAudioDBAPIKey != ""
}

func (k capabilities) HasGenius() bool {
	return k.cfg.GeniusAccessToken != ""
}

func (k capabilities) HasTrackers() bool {
	return k.cfg.GoogleSheetsAPIKey != ""
}

func (k capabilities) HasMusicBrainz() bool {
	return k.cfg.MusicBrainzUserAgent != ""
}

func (k capabilities) HasDiscogs() bool {
	return k.cfg.DiscogsToken != ""
}

func (k capabilities) HasSpotify() bool {
	return k.cfg.SpotifyEnabled
}

func (k capabilities) HasSoundCloud() bool {
	return k.cfg.SoundCloudEnabled
}

func (k capabilities) HasAppleMusic() bool {
	return k.cfg.AppleMusicEnabled
}

func (k capabilities) HasAmazonMusic() bool {
	return k.cfg.AmazonMusicEnabled
}

func (k capabilities) HasYouTubeMusic() bool {
	return k.cfg.YtMusicEnabled
}

func (k capabilities) HasAlertEmail() bool {
	return k.cfg.ResendAPIKey != "" && k.cfg.AlertEmailTo != ""
}

func (k capabilities) HasNowPlayingEnrichment() bool {
	return k.cfg.NowPlayingEnrichmentEnabled
}

func (k capabilities) HasTelemetryExport() bool {
	return k.cfg.OTLPEndpoint != ""
}

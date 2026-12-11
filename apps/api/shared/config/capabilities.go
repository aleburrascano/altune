package config

type capabilities struct{ cfg *Config }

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

func (k capabilities) HasSLOEval() bool {
	return k.cfg.SLOEval == sloEvalOn
}

func (k capabilities) HasNowPlayingEnrichment() bool {
	return k.cfg.NowPlayingEnrichmentEnabled
}

func (k capabilities) HasTelemetryExport() bool {
	return k.cfg.OTLPEndpoint != ""
}

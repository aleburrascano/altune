package handler

import (
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"net/http"
	"time"
)

const (
	rateAudioStream   = "audio-stream"
	rateAudioURLs     = "audio-urls"
	rateTrackWrite    = "track-write"
	ratePlaylistWrite = "playlist-write"
)

func asUser() apispec.Option { return apispec.Auth(apispec.AuthUser) }

func unlimited() apispec.Option { return apispec.Rate(apispec.RateNone) }

func natural() apispec.Option { return apispec.Write(apispec.WriteNatural) }

const (
	audioURLRateInterval   = 250 * time.Millisecond
	trackWriteRateInterval = 500 * time.Millisecond

	streamRateBurst        = 120
	audioURLRateBurst      = 300
	trackWriteRateBurst    = 200
	playlistWriteRateBurst = 60
)

var (
	streamRateLimit        = httpserver.RateLimit{Every: time.Second, Burst: streamRateBurst}
	audioURLRateLimit      = httpserver.RateLimit{Every: audioURLRateInterval, Burst: audioURLRateBurst}
	trackWriteRateLimit    = httpserver.RateLimit{Every: trackWriteRateInterval, Burst: trackWriteRateBurst}
	playlistWriteRateLimit = httpserver.RateLimit{Every: time.Second, Burst: playlistWriteRateBurst}
)

type rateLimitMiddleware = func(http.Handler) http.Handler

func newAudioRateLimiter(limit httpserver.RateLimit, now clock.Func) rateLimitMiddleware {
	return requestuser.LimitPerUser(limit, now, errAudioRateLimited, nil)
}

func newWriteRateLimiter(limit httpserver.RateLimit, now clock.Func) rateLimitMiddleware {
	return requestuser.LimitPerUser(limit, now, errWriteRateLimited, nil)
}

package outbound

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/platform/outbound/internal/adapters/pacing"
	"altune/api/platform/outbound/internal/adapters/youtubemusic"
	"altune/api/platform/outbound/internal/adapters/ytdlp"
	"altune/api/platform/outbound/internal/core"
	"fmt"
	"net/http"
)

type Deps struct {
	OnRetry func(host string)
}

func New(d Deps) (http.RoundTripper, error) {
	live, err := egress.NewLiveTransport(d.OnRetry)
	if err != nil {
		return nil, fmt.Errorf("outbound: %w", err)
	}
	return live, nil
}

type (
	BadPayloadError            = egress.BadPayloadError
	Policy                     = egress.Policy
	ReqOption                  = egress.ReqOption
	StatusError                = egress.StatusError
	TransportOptions           = egress.TransportOptions
	YouTubeMusicBudgetSettings = youtubemusic.Settings
)

const (
	BreakerByClient       = egress.BreakerByClient
	BreakerNone           = egress.BreakerNone
	RetryByTransport      = egress.RetryByTransport
	RetryNone             = egress.RetryNone
	YouTubeMusicBaseURL   = youtubemusic.MusicURL
	YouTubeMusicUserAgent = youtubemusic.UserAgent
)

var (
	BackgroundLane      = pacing.Background
	HostRefused         = core.IsRefusal
	TrackRefusals       = pacing.TrackRefusals
	ErrNoSpareCapacity  = pacing.ErrNoSpareCapacity
	ErrBackgroundHalted = pacing.ErrBackgroundHalted
	DefaultTransport    = egress.DefaultTransport
	TransportRetries    = egress.TransportRetries
	DoCapped            = egress.DoCapped
	ErrBodyTooLarge     = egress.ErrBodyTooLarge
	GetBytes            = egress.GetBytes
	GetBytesCapped      = egress.GetBytesCapped
	GetBytesPrefix      = egress.GetBytesPrefix
	GetJSON             = egress.GetJSON
	IsAuthStatus        = egress.IsAuthStatus
	MustNewClient       = egress.MustNewClient
	NewClient           = egress.NewClient
	NewGuardedTransport = egress.NewGuardedTransport
	NewTransport        = egress.NewTransport
	PostBytesCapped     = egress.PostBytesCapped
	PostBytesCappedOK   = egress.PostBytesCappedOK
	Send                = egress.Send
	NewCappedClient     = egress.NewCappedClient
	WithHeader          = egress.WithHeader

	NewYouTubeMusicBudget        = youtubemusic.NewBudget
	ReserveYouTubeMusicSlot      = youtubemusic.ReserveSlot
	YouTubeMusicBody             = youtubemusic.Body
	YouTubeMusicEndpointURL      = youtubemusic.URL
	YouTubeMusicHasExplicitBadge = youtubemusic.HasExplicitBadge

	YtdlpDumpJSONFrom                 = ytdlp.DumpJSONFrom
	YtdlpOutputShowsSourceUnavailable = core.YtdlpOutputShowsSourceUnavailable
)

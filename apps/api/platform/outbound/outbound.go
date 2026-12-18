package outbound

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/platform/outbound/internal/adapters/pacing"
	"altune/api/platform/outbound/internal/adapters/youtubemusic"
	"altune/api/platform/outbound/internal/adapters/ytdlp"
	"altune/api/platform/outbound/internal/domain"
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
	PersistentAuthError        = egress.PersistentAuthError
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
	BodyCap               = egress.BodyCap
	YouTubeMusicBaseURL   = youtubemusic.MusicURL
	YouTubeMusicUserAgent = youtubemusic.UserAgent
)

var (
	BackgroundLane      = pacing.Background
	PatientLane         = pacing.PatientBackground
	HostRefused         = domain.IsRefusal
	TrackRefusals       = pacing.TrackRefusals
	OnRefusal           = pacing.OnRefusal
	StrictLane          = pacing.Strict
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
	GetJSONWithStatus   = egress.GetJSONWithStatus
	GetText             = egress.GetText
	IsAuthStatus        = egress.IsAuthStatus
	MustNewClient       = egress.MustNewClient
	NewClient           = egress.NewClient
	NewGuardedTransport = egress.NewGuardedTransport
	NewHeadRequest      = egress.NewHeadRequest
	NewTransport        = egress.NewTransport
	PostBytesCapped     = egress.PostBytesCapped
	PostBytesCappedOK   = egress.PostBytesCappedOK
	PostJSON            = egress.PostJSON
	Send                = egress.Send
	NewCappedClient     = egress.NewCappedClient
	WithHeader          = egress.WithHeader

	NewYouTubeMusicBudget        = youtubemusic.NewBudget
	ReserveYouTubeMusicSlot      = youtubemusic.ReserveSlot
	YouTubeMusicBody             = youtubemusic.Body
	YouTubeMusicEndpointURL      = youtubemusic.URL
	YouTubeMusicHasExplicitBadge = youtubemusic.HasExplicitBadge

	YtdlpDumpJSON                     = ytdlp.DumpJSON
	YtdlpDumpJSONFrom                 = ytdlp.DumpJSONFrom
	YtdlpOutputShowsSourceUnavailable = domain.YtdlpOutputShowsSourceUnavailable
)

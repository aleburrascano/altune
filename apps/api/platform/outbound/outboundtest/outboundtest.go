package outboundtest

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/platform/outbound/internal/adapters/youtubemusic"
)

var (
	ErrNonPublicAddr             = egress.ErrNonPublicAddr
	ErrYouTubeMusicBudgetRefused = youtubemusic.ErrBudgetRefused
)

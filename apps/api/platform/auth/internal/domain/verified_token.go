package domain

import (
	"altune/api/shared/ids"
	"time"
)

type VerifiedToken struct {
	UserID    ids.UserId
	ExpiresAt time.Time
}

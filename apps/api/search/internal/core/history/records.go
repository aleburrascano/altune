package history

import (
	"altune/api/shared/ids"
	"time"
)

type SearchHistoryEntry struct {
	ID                     ids.EntityId
	UserId                 ids.UserId
	Query                  string
	QueryNorm              string
	ExecutedAt             time.Time
	ResultClickedSignature *string
}

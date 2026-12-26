package memory

import (
	"altune/api/shared/ids"
)

func NewUser() ids.UserId {
	return ids.Source(ids.Real).NewUserId()
}

package event

import (
	"altune/api/search/internal/ports"
	"context"
)

func EraseDeletedIdentities(context.Context, []ports.DeletedUserDataEraser) error {
	return nil
}

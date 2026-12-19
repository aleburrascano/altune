package handler

import (
	"altune/api/platform/eventstream/internal/core"
	"errors"
)

func connLimitLogEvent(err error) string {
	if errors.Is(err, core.ErrGlobalConnLimit) {
		return "sse.global_connection_limit"
	}
	return "sse.connection_limit"
}

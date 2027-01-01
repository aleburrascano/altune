package core

import (
	"altune/api/shared/resilience"
	"errors"
)

var (
	ErrProviderRateLimitQueueTimeout = resilience.ErrQueueTimeout
	ErrHandlerClockRequired          = errors.New("handler: the discovery handler requires a clock")
	ErrHandlerServiceRequired        = errors.New("handler: the discovery handler requires every service")
)

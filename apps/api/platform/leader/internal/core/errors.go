package core

import (
	"errors"
	"fmt"
)

var (
	ErrLeadershipLost = errors.New("leader: leadership lost")
	ErrNotLeader      = errors.New("leader: this instance is not the leader")
)

var (
	ErrLocksRequired   = errors.New("an election needs a lock store")
	ErrIntervalTooLow  = errors.New("an election needs an interval above zero")
	ErrIntervalTooHigh = fmt.Errorf("an election needs an interval of at most %v", maxInterval)
	ErrClockRequired   = errors.New("an election needs a clock")
	ErrTickerRequired  = errors.New("an election needs a ticker")
	ErrTimeoutRequired = errors.New("an election needs a timeout")
	ErrLoggerRequired  = errors.New("an election needs a logger")
	ErrMetricsRequired = errors.New("an election needs a metrics registry")
)

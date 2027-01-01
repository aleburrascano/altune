package core

import (
	"errors"
	"fmt"
)

var ErrLeadershipLost = errors.New("leader: leadership lost")

var (
	ErrLocksRequired   = errors.New("an election needs a lock store")
	ErrIntervalTooLow  = errors.New("an election needs an interval above zero")
	ErrIntervalTooHigh = fmt.Errorf("an election needs an interval of at most %v", MaxInterval)
	ErrClockRequired   = errors.New("an election needs a clock")
	ErrTimerRequired   = errors.New("an election needs a timer")
	ErrTickerRequired  = errors.New("an election needs a ticker")
)

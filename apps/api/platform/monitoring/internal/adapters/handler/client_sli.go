package handler

import (
	"time"
)

const (
	maxClientSLISpan    = 24 * time.Hour
	clientSLITimeout    = 5 * time.Second
	maxUnixMilliseconds = 1 << 53
)

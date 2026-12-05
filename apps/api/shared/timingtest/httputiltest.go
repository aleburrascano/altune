package timingtest

import "altune/api/shared/timingtest/internal/adapters/slowconn"

var (
	NewSmallBufferServer = slowconn.NewServer
	SendGet              = slowconn.Get
	ReadResponse         = slowconn.ReadResponse
)

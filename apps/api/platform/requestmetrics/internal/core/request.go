package core

import "time"

const (
	OtherMethod   = "_OTHER"
	MaxRowNameLen = 200
)

type Request struct {
	Method        string
	Route         string
	Duration      time.Duration
	Status        int
	RejectReason  string
	Authenticated bool
}

func KnownMethod(method string) string {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE":
		return method
	default:
		return OtherMethod
	}
}

package core

import "time"

type Request struct {
	Method        string
	Route         string
	Duration      time.Duration
	Status        int
	RejectReason  string
	Authenticated bool
}

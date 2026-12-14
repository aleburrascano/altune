package domain

import "time"

type Tap struct {
	SearchID  SearchID
	QueryNorm string
	Kind      string
	Signature string
	Position  int
	At        time.Time
}

type Refusal struct {
	SearchID  SearchID
	QueryNorm string
	Signature string
	At        time.Time
}

type Signals struct {
	Taps     []Tap
	Refusals []Refusal
	Lost     int
}

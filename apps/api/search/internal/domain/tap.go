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

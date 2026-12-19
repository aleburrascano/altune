package core

import (
	"time"
)

type Signal struct {
	At     time.Time
	Kind   string
	Text   string
	CorrID CorrelationID
}

package domain

import (
	"time"
)

type Event struct {
	Type      string
	Timestamp time.Time
	User      string
	Subject   string
	CorrID    CorrelationID
}

type LogRecord struct {
	Time    time.Time
	Level   string
	Message string
	Fields  map[string]string
}

package domain

import (
	"errors"
	"time"
)

type Spend struct {
	Amount      float64
	Currency    string
	PeriodStart time.Time
	PeriodEnd   time.Time
	Lines       []SpendLine
}

type SpendLine struct {
	Service string
	Amount  float64
}

type SpendSourceDownError struct {
	Err error
}

func (e *SpendSourceDownError) Error() string {
	return "oci: usage-api unavailable: " + e.Err.Error()
}

func (e *SpendSourceDownError) Unwrap() error { return e.Err }

func IsSpendSourceDown(err error) bool {
	var sd *SpendSourceDownError
	return errors.As(err, &sd)
}

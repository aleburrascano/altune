package domain

import (
	"context"
	"time"
)

type Point struct {
	At    time.Time
	Value float64
}

type Minute struct {
	At  time.Time
	Min float64
	Max float64
	Avg float64
}

type Series interface {
	Record(ctx context.Context, bucket, series string, p Point)
	Query(ctx context.Context, bucket, series string, from, to time.Time) ([]Point, error)
}

type DiscardSeries struct{}

func (DiscardSeries) Record(context.Context, string, string, Point) {}

func (DiscardSeries) Query(context.Context, string, string, time.Time, time.Time) ([]Point, error) {
	return nil, nil
}

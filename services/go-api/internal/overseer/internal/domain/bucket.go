package domain

import (
	"context"
	"time"
)

type BucketID string

type Meta struct {
	ID    BucketID
	Title string
}

type Bucket interface {
	Meta() Meta
	Collect(ctx context.Context) ([]Signal, error)
	Store(ctx context.Context, signals []Signal)
	Snapshot() Snapshot
	UseSeries(s Series)
	KeySeries() string
	Start(ctx context.Context)
	Wait()
	Rings() map[string]*RingStore
}

type Inert struct{}

func (Inert) UseSeries(Series)             {}
func (Inert) KeySeries() string            { return "" }
func (Inert) Start(context.Context)        {}
func (Inert) Wait()                        {}
func (Inert) Rings() map[string]*RingStore { return nil }

type CollectStatus struct {
	Healthy   bool
	LastCycle time.Time
	OK        int
	Failed    int
}

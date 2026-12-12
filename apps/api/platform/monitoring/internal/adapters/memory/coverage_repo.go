package memory

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"context"
	"sync"
	"time"
)

var _ ports.CoverageReader = (*CoverageRepo)(nil)

type coverageEvent struct {
	channel   domain.RefusalChannel
	platform  string
	eventType string
	at        time.Time
}

type CoverageRepo struct {
	mu       sync.Mutex
	events   []coverageEvent
	refusals *RefusalRepo
}

func NewCoverageRepo(refusals *RefusalRepo) *CoverageRepo {
	if refusals == nil {
		panic("memory.NewCoverageRepo: a refusal repo is required")
	}
	return &CoverageRepo{refusals: refusals}
}

func (r *CoverageRepo) Record(channel domain.RefusalChannel, platform, eventType string, at time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, coverageEvent{channel: channel, platform: platform, eventType: eventType, at: at})
}

type coverageCell struct {
	channel  domain.RefusalChannel
	platform domain.RefusalPlatform
}

func (r *CoverageRepo) Coverage(_ context.Context, since, until time.Time) (domain.CoverageReport, error) {
	report := domain.EmptyCoverage(since, until)
	r.mu.Lock()
	counts := map[coverageCell]int64{}
	types := map[coverageCell]map[string]bool{}
	for _, e := range r.events {
		if e.at.Before(since) || !e.at.Before(until) {
			continue
		}
		cell := coverageCell{channel: e.channel, platform: domain.CoveragePlatformOf(e.platform)}
		counts[cell]++
		if types[cell] == nil {
			types[cell] = map[string]bool{}
		}
		types[cell][e.eventType] = true
	}
	r.mu.Unlock()
	for cell, n := range counts {
		report.AddEvents(cell.platform, cell.channel, n, int64(len(types[cell])))
	}
	from := domain.RefusalHourOf(since)
	for key, n := range r.refusals.Cells() {
		if !key.Hour.Before(from) && key.Hour.Before(until) {
			report.AddRefusals(key.Platform, key.Reason, int64(n))
		}
	}
	return report, nil
}

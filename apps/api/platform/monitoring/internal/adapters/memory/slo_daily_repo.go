package memory

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

var _ ports.SLOStore = (*SLOStore)(nil)

type sloInstance struct {
	query      domain.SLOQueryID
	at         time.Time
	platform   string
	appVersion string
	good       []string
}

type dailyKey struct {
	slo        string
	day        string
	platform   string
	appVersion string
}

type dailyCounts struct {
	good  uint64
	total uint64
}

type SLOStore struct {
	mu        sync.Mutex
	instances []sloInstance
	daily     map[dailyKey]dailyCounts
	queryErr  error
	upsertErr error
	totalsErr error
	runs      int
}

func NewSLOStore() *SLOStore {
	return &SLOStore{daily: map[dailyKey]dailyCounts{}}
}

func (s *SLOStore) Add(id domain.SLOQueryID, at time.Time, platform, appVersion string, goodColumns ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.instances = append(s.instances, sloInstance{query: id, at: at, platform: platform, appVersion: appVersion, good: goodColumns})
}

func (s *SLOStore) FailQueries(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queryErr = err
}

func (s *SLOStore) FailUpserts(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.upsertErr = err
}

func (s *SLOStore) FailTotals(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.totalsErr = err
}

func (s *SLOStore) QueryRuns() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.runs
}

type rowKey struct {
	platform   string
	appVersion string
}

func (s *SLOStore) RunQuery(_ context.Context, id domain.SLOQueryID, since, until time.Time) ([]domain.SLOQueryRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs++
	if s.queryErr != nil {
		return nil, s.queryErr
	}
	grouped := map[rowKey]*domain.SLOQueryRow{}
	for _, in := range s.instances {
		if in.query != id || in.at.Before(since) || !in.at.Before(until) {
			continue
		}
		key := rowKey{in.platform, in.appVersion}
		row := grouped[key]
		if row == nil {
			row = &domain.SLOQueryRow{Platform: in.platform, AppVersion: in.appVersion, Good: map[string]uint64{}}
			grouped[key] = row
		}
		row.Total++
		for _, column := range in.good {
			row.Good[column]++
		}
	}
	out := make([]domain.SLOQueryRow, 0, len(grouped))
	for _, row := range grouped {
		out = append(out, *row)
	}
	slices.SortFunc(out, func(a, b domain.SLOQueryRow) int {
		if a.Platform != b.Platform {
			return strings.Compare(a.Platform, b.Platform)
		}
		return strings.Compare(a.AppVersion, b.AppVersion)
	})
	return out, nil
}

func (s *SLOStore) UpsertDaily(_ context.Context, day time.Time, rows []domain.SLODailyRow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.upsertErr != nil {
		return s.upsertErr
	}
	for _, r := range rows {
		key := dailyKey{slo: r.SLO, day: day.UTC().Format(time.DateOnly), platform: r.Platform, appVersion: r.AppVersion}
		s.daily[key] = dailyCounts{good: min(r.Good, r.Total), total: r.Total}
	}
	return nil
}

func (s *SLOStore) DailyTotals(_ context.Context, since, until time.Time) ([]domain.SLODailyTotal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.totalsErr != nil {
		return nil, s.totalsErr
	}
	from, to := since.UTC().Format(time.DateOnly), until.UTC().Format(time.DateOnly)
	sums := map[string]*domain.SLODailyTotal{}
	for key, c := range s.daily {
		if key.day < from || key.day >= to {
			continue
		}
		t := sums[key.slo]
		if t == nil {
			t = &domain.SLODailyTotal{SLO: key.slo}
			sums[key.slo] = t
		}
		t.Good += c.good
		t.Total += c.total
	}
	out := make([]domain.SLODailyTotal, 0, len(sums))
	for _, t := range sums {
		out = append(out, *t)
	}
	slices.SortFunc(out, func(a, b domain.SLODailyTotal) int { return strings.Compare(a.SLO, b.SLO) })
	return out, nil
}

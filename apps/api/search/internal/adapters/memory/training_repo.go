package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"slices"
	"strings"
	"sync"
)

var _ ports.TrainingStore = (*TrainingStore)(nil)

type TrainingStore struct {
	mu      sync.Mutex
	records []core.TrainingRecord
	pages   []core.TrainingPage
	erased  map[core.SearchID]bool
	Err     error
}

func (s *TrainingStore) ForgetSearch(id core.SearchID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.erased == nil {
		s.erased = map[core.SearchID]bool{}
	}
	s.erased[id] = true
	s.records = slices.DeleteFunc(s.records, func(rec core.TrainingRecord) bool { return rec.SearchID == id })
}

func (s *TrainingStore) CapturedKeys(_ context.Context) (map[core.TrainingKey]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	keys := make(map[core.TrainingKey]bool, len(s.records))
	for _, rec := range s.records {
		keys[rec.Key()] = true
	}
	return keys, nil
}

func (s *TrainingStore) AddRecords(_ context.Context, records []core.TrainingRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return s.Err
	}
	have := make(map[core.TrainingKey]bool, len(s.records))
	for _, rec := range s.records {
		have[rec.Key()] = true
	}
	for _, rec := range records {
		if !rec.Label.Valid() || rec.Signature == "" || rec.Group == "" {
			return core.ErrModelInvalid
		}
		if !have[rec.Key()] && !s.erased[rec.SearchID] {
			have[rec.Key()] = true
			s.records = append(s.records, rec)
		}
	}
	return nil
}

func (s *TrainingStore) Records(_ context.Context) ([]core.TrainingRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	out := slices.Clone(s.records)
	slices.SortStableFunc(out, func(a, b core.TrainingRecord) int { return a.At.Compare(b.At) })
	return out, nil
}

func (s *TrainingStore) CapturedSeeds(_ context.Context) (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	seeds := make(map[string]bool, len(s.pages))
	for _, page := range s.pages {
		seeds[page.Seed] = true
	}
	return seeds, nil
}

func (s *TrainingStore) AddPages(_ context.Context, pages []core.TrainingPage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return s.Err
	}
	for _, page := range pages {
		if page.Seed == "" {
			return core.ErrModelInvalid
		}
		if !slices.ContainsFunc(s.pages, func(p core.TrainingPage) bool { return p.Seed == page.Seed }) {
			s.pages = append(s.pages, page)
		}
	}
	return nil
}

func (s *TrainingStore) Pages(_ context.Context) ([]core.TrainingPage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	out := slices.Clone(s.pages)
	slices.SortFunc(out, func(a, b core.TrainingPage) int { return strings.Compare(a.Seed, b.Seed) })
	return out, nil
}

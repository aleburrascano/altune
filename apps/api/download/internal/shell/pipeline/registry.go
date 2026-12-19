package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/logging"
	"altune/api/shared/parallel"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var ErrNoAudioSources = errors.New("no audio sources configured")

type SourceRegistry struct {
	sources   []ports.AudioSource
	fallback  []ports.AudioSource
	previewed map[core.SourceName]ports.PreviewFetcher
}

func NewSourceRegistry(sources ...ports.AudioSource) *SourceRegistry {
	return &SourceRegistry{sources: liveSources(sources)}
}

func NewSourceRegistryWithFallback(first, fallback []ports.AudioSource, previewing ...ports.PreviewingSource) *SourceRegistry {
	previewed := make(map[core.SourceName]ports.PreviewFetcher, len(previewing))
	for _, source := range previewing {
		previewed[source.Name()] = source
	}
	return &SourceRegistry{sources: liveSources(first), fallback: liveSources(fallback), previewed: previewed}
}

func liveSources(sources []ports.AudioSource) []ports.AudioSource {
	live := make([]ports.AudioSource, 0, len(sources))
	for _, s := range sources {
		if s != nil {
			live = append(live, s)
		}
	}
	return live
}

func (r *SourceRegistry) all() []ports.AudioSource {
	return append(append([]ports.AudioSource{}, r.sources...), r.fallback...)
}

func (r *SourceRegistry) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	res, err := r.FindReportingOutage(ctx, req)
	return res.Candidates, err
}

type FindResult struct {
	Candidates      []core.AudioCandidate
	Outage          error
	FallbackSkipped bool
}

func (r *SourceRegistry) FindReportingOutage(ctx context.Context, req core.FindRequest) (FindResult, error) {
	if len(r.sources) == 0 && len(r.fallback) == 0 {
		return FindResult{}, ErrNoAudioSources
	}

	if req.Tier == core.TierFallbackOnly {
		slots, errs := findAll(ctx, req, r.fallback)
		return mergeSlotsReportingOutage(ctx, r.fallback, slots, errs)
	}
	slots, errs := findAll(ctx, req, r.sources)
	if len(r.fallback) == 0 {
		return mergeSlotsReportingOutage(ctx, r.sources, slots, errs)
	}
	if anyResolved(slots) {
		res, err := mergeSlotsReportingOutage(ctx, r.sources, slots, errs)
		res.FallbackSkipped = true
		return res, err
	}
	fallbackSlots, fallbackErrs := findAll(ctx, req, r.fallback)
	return mergeSlotsReportingOutage(ctx, r.all(), append(slots, fallbackSlots...), append(errs, fallbackErrs...))
}

func findAll(ctx context.Context, req core.FindRequest, sources []ports.AudioSource) ([][]core.AudioCandidate, []error) {
	slots := make([][]core.AudioCandidate, len(sources))
	errs := make([]error, len(sources))

	g := parallel.New("acquisition.source_find_panic", len(sources))
	for i, source := range sources {
		g.Go(ctx, func() { slots[i], errs[i] = findOne(ctx, req, source) })
	}
	_ = g.Wait()
	return slots, errs
}

func findOne(ctx context.Context, req core.FindRequest, source ports.AudioSource) ([]core.AudioCandidate, error) {
	var found []core.AudioCandidate
	var err error
	panicked := background.SafeRun(ctx, "acquisition.source_find_panic", func() { found, err = findStamped(ctx, req, source) })
	if panicked != nil {
		return nil, fmt.Errorf("source %s: %w", source.Name(), panicked)
	}
	return found, err
}

func findStamped(ctx context.Context, req core.FindRequest, source ports.AudioSource) ([]core.AudioCandidate, error) {
	candidates, err := source.Find(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("source %s: %w", source.Name(), err)
	}
	return stampSource(source.Name(), candidates), nil
}

func anyResolved(slots [][]core.AudioCandidate) bool {
	for _, slot := range slots {
		for _, c := range slot {
			if c.IsResolved() {
				return true
			}
		}
	}
	return false
}

func mergeSlotsReportingOutage(
	ctx context.Context,
	sources []ports.AudioSource,
	slots [][]core.AudioCandidate,
	errs []error,
) (FindResult, error) {
	candidates, outage, err := core.CollectCandidatesReportingOutage(core.CandidateSearches{
		Count: len(sources),
		Run:   func(i int) ([]core.AudioCandidate, error) { return slots[i], errs[i] },
		OnSuccess: func(i int, candidates []core.AudioCandidate) {
			slog.InfoContext(ctx, "acquisition.source_find_results",
				logging.KeySource, sources[i].Name(), "candidates", len(candidates))
			for _, c := range candidates {
				if !c.HasSourceKey() {
					slog.WarnContext(ctx, "acquisition.candidate_dropped_no_source_key", logging.KeyURL, c.URL, logging.KeySource, c.Source)
				}
			}
		},
		OnError: func(i int, err error) {
			slog.WarnContext(ctx, "acquisition.source_find_failed",
				logging.KeySource, sources[i].Name(), logging.KeyError, redact.LogError(err))
		},
		AllFailed: func(firstErr error) error {
			return fmt.Errorf("every audio source failed: %w", firstErr)
		},
	})
	if err != nil {
		return FindResult{Candidates: candidates, Outage: outage}, fmt.Errorf("find candidates across sources: %w", err)
	}
	return FindResult{Candidates: candidates, Outage: outage}, nil
}

func stampSource(name core.SourceName, candidates []core.AudioCandidate) []core.AudioCandidate {
	out := make([]core.AudioCandidate, 0, len(candidates))
	for _, c := range candidates {
		c.Source = name
		out = append(out, c)
	}
	return out
}

func (r *SourceRegistry) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	for _, s := range r.all() {
		if s.Name() == candidate.Source {
			return s.Fetch(ctx, candidate, outDir)
		}
	}
	return core.FetchedAudio{}, fmt.Errorf("no source named %q for candidate %q", candidate.Source, candidate.URL)
}

func (r *SourceRegistry) PreviewFetcherFor(candidate core.AudioCandidate) (ports.PreviewFetcher, bool) {
	fetcher, ok := r.previewed[candidate.Source]
	return fetcher, ok
}

package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/parallel"
	"altune/api/shared/redact"
	"context"
	"errors"
	"log/slog"
	"sort"
	"time"
)

type identityContentFetch func(ctx context.Context, p ports.ArtistContentProvider, provider domain.Provider, externalID string) ([]domain.SearchResult, error)

const detailFanOutTimeout = 10 * time.Second

type identityJob struct {
	provider domain.Provider
	p        ports.ArtistContentProvider
	id       string
	call     BreakerCall
}

type identityContent struct {
	providers   map[domain.Provider]ports.ArtistContentProvider
	anchoring   Anchoring
	discography DiscographyObserver
	breaker     *CircuitBreaker
	facts       *Facts
	models      *ModelHolder
}

func (s identityContent) admitIdentityJobs(ctx context.Context, identity ResolvedArtistIdentity) (jobs []identityJob, partial bool) {
	for _, name := range orderedProviderNames(s.providers) {
		call, ok := AdmitProviderCall(ctx, s.breaker, name)
		id := providerContentID(identity, name)
		if !ok {
			partial = partial || id != ""
			continue
		}
		if id == "" {
			call.Release()
			continue
		}
		jobs = append(jobs, identityJob{provider: name, p: s.providers[name], id: id, call: call})
	}
	return jobs, partial
}

type ReleaseListing struct {
	Provider domain.Provider
	Releases []domain.SearchResult
}

func (s identityContent) albumListings(ctx context.Context, identity ResolvedArtistIdentity) (listings []ReleaseListing, partial bool, firstErr error) {
	callerCtx := ctx
	ctx, cancel := context.WithTimeout(ctx, detailFanOutTimeout)
	defer cancel()

	jobs, partial := s.admitIdentityJobs(callerCtx, identity)
	outcomes := runIdentityJobs(ctx, callerCtx, jobs, func(ctx context.Context, p ports.ArtistContentProvider, provider domain.Provider, id string) ([]domain.SearchResult, error) {
		return p.GetArtistAlbums(ctx, provider, id)
	})
	for i, j := range jobs {
		o := outcomes[i]
		partial = partial || o.failed || o.truncated
		if firstErr == nil {
			firstErr = o.err
		}
		if len(o.results) > 0 {
			listings = append(listings, ReleaseListing{Provider: j.provider, Releases: o.results})
		}
	}
	return listings, partial, firstErr
}

func (s identityContent) fanOutByIdentity(ctx context.Context, identity ResolvedArtistIdentity, fetch identityContentFetch) (groups [][]domain.SearchResult, partial bool) {
	callerCtx := ctx
	ctx, cancel := context.WithTimeout(ctx, detailFanOutTimeout)
	defer cancel()

	jobs, partial := s.admitIdentityJobs(callerCtx, identity)

	outcomes := runIdentityJobs(ctx, callerCtx, jobs, fetch)
	groups, jobsPartial := collectIdentityOutcomes(callerCtx, jobs, outcomes)
	return groups, partial || jobsPartial
}

type identityOutcome struct {
	results   []domain.SearchResult
	failed    bool
	truncated bool
	err       error
}

func runIdentityJobs(ctx, callerCtx context.Context, jobs []identityJob, fetch identityContentFetch) []identityOutcome {
	outcomes := make([]identityOutcome, len(jobs))
	g := parallel.New("artist_content.fanout.provider_panic", len(jobs))
	for i, j := range jobs {
		outcomes[i].failed = true
		g.Go(ctx, func() { outcomes[i] = runIdentityJob(ctx, callerCtx, j, fetch) }, "provider", j.provider.String())
	}
	_ = g.Wait()
	return outcomes
}

func runIdentityJob(ctx, callerCtx context.Context, j identityJob, fetch identityContentFetch) identityOutcome {
	res, err := RunAdmitted(callerCtx, j.call, BreakerOutcome,
		func() ([]domain.SearchResult, error) { return fetch(ctx, j.p, j.provider, j.id) })
	o := identityOutcome{results: res, err: err}
	if IsPartialResult(err) {
		o.truncated = true
		o.err = nil
	}
	o.failed = o.err != nil
	return o
}

func collectIdentityOutcomes(callerCtx context.Context, jobs []identityJob, outcomes []identityOutcome) (groups [][]domain.SearchResult, partial bool) {
	groups = make([][]domain.SearchResult, 0, len(outcomes))
	var failures []any
	for i, j := range jobs {
		o := outcomes[i]
		if o.failed || o.truncated {
			partial = true
		}
		if attr, ok := fanOutFailureAttr(callerCtx, j.provider, j.id, o.err); ok {
			failures = append(failures, attr)
		}
		if len(o.results) > 0 {
			groups = append(groups, o.results)
		}
	}
	if len(failures) > 0 {
		slog.WarnContext(callerCtx, "artist_content.fanout.provider_failed", slog.Group("failed", failures...))
	}
	return groups, partial
}

func fanOutFailureAttr(callerCtx context.Context, provider domain.Provider, externalID string, err error) (slog.Attr, bool) {
	if err == nil || callerCtx.Err() != nil || errors.Is(err, context.Canceled) {
		return slog.Attr{}, false
	}
	return slog.Group(provider.String(), "external_id", externalID, logging.KeyError, redact.Secrets(err.Error())), true
}

var providerFanOutPriority = []domain.Provider{
	domain.CanonicalContentProvider,
	domain.ProviderAppleMusic,
	domain.ProviderSpotify,
	domain.ProviderITunes,
	domain.ProviderSoundCloud,
}

func orderedProviderNames(providers map[domain.Provider]ports.ArtistContentProvider) []domain.Provider {
	out := make([]domain.Provider, 0, len(providers))
	seen := make(map[domain.Provider]bool, len(providers))
	for _, name := range providerFanOutPriority {
		if _, ok := providers[name]; ok {
			out = append(out, name)
			seen[name] = true
		}
	}
	var rest []domain.Provider
	for name := range providers {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].String() < rest[j].String() })
	return append(out, rest...)
}

func (s identityContent) identityAlbums(ctx context.Context, identity ResolvedArtistIdentity, artistRef string) (albums []domain.SearchResult, partial bool) {
	groups, partial := s.identityReleaseGroups(ctx, identity, func(ctx context.Context, p ports.ArtistContentProvider, provider domain.Provider, id string) ([]domain.SearchResult, error) {
		return p.GetArtistAlbums(ctx, provider, id)
	})
	groups, anchorFailed := s.anchoring.verifyGroups(ctx, identity, groups)
	groups, filled := s.fillFacts(ctx, groups)
	merged := domain.MergeReleases(groups, s.models.Current().Matcher)
	s.facts.Settle(ctx, filled, mergedResults(merged))
	s.discography.emit(ctx, artistRef, merged)
	kept := dropSoundCloudOnly(identity, domain.FilterCohesive(domain.FilterKept(merged)))
	out := make([]domain.SearchResult, 0, len(kept))
	for i := range kept {
		r := kept[i].Result
		domain.NormalizeReleaseYear(&r)
		stampRecordType(&r, domain.NormalizeRecordType(kept[i]))
		out = append(out, r)
	}
	domain.SortByReleaseDateDesc(out, domain.AlbumReleaseSortKey)
	return out, partial || anchorFailed || !filled.Complete
}

func (s identityContent) identityTopTracks(ctx context.Context, identity ResolvedArtistIdentity) (tracks []domain.SearchResult, partial bool) {
	groups, partial := s.identityReleaseGroups(ctx, identity, func(ctx context.Context, p ports.ArtistContentProvider, provider domain.Provider, id string) ([]domain.SearchResult, error) {
		return p.GetArtistTopTracks(ctx, provider, id)
	})
	groups = s.anchoring.dropMixedPageTracks(ctx, identity, groups, s.albumReleaseGroups)
	groups, filled := s.fillFacts(ctx, groups)
	merged := domain.MergeReleases(groups, s.models.Current().Matcher)
	s.facts.Settle(ctx, filled, mergedResults(merged))
	kept := dropSoundCloudOnly(identity, domain.FilterCohesive(domain.FilterKept(merged)))
	sort.SliceStable(kept, func(i, j int) bool {
		return len(kept[i].Providers) > len(kept[j].Providers)
	})
	out := make([]domain.SearchResult, 0, len(kept))
	for _, m := range kept {
		out = append(out, m.Result)
	}
	return out, partial || !filled.Complete
}

func (s identityContent) fillFacts(ctx context.Context, groups []domain.ReleaseGroup) ([]domain.ReleaseGroup, FactsFilled) {
	listings := make([][]domain.SearchResult, len(groups))
	for i, g := range groups {
		listings[i] = g.Releases
	}
	var took time.Duration
	filled := s.facts.Fill(ctx, listings, &took)
	withFacts := make([]domain.ReleaseGroup, len(groups))
	for i, g := range groups {
		g.Releases = filled.Groups[i]
		withFacts[i] = g
	}
	return withFacts, filled
}

func mergedResults(merged []domain.MergedRelease) []domain.SearchResult {
	results := make([]domain.SearchResult, len(merged))
	for i, m := range merged {
		results[i] = m.Result
	}
	return results
}

func (s identityContent) albumReleaseGroups(ctx context.Context, identity ResolvedArtistIdentity) []domain.ReleaseGroup {
	groups, _ := s.identityReleaseGroups(ctx, identity, func(ctx context.Context, p ports.ArtistContentProvider, provider domain.Provider, id string) ([]domain.SearchResult, error) {
		return p.GetArtistAlbums(ctx, provider, id)
	})
	return groups
}

func (s identityContent) identityReleaseGroups(ctx context.Context, identity ResolvedArtistIdentity, fetch identityContentFetch) (releaseGroups []domain.ReleaseGroup, partial bool) {
	idGroups, partial := s.fanOutByIdentity(ctx, identity, fetch)
	groups := make([]domain.ReleaseGroup, 0, len(idGroups))
	for _, g := range idGroups {
		groups = append(groups, domain.ReleaseGroup{Releases: g, IDVerified: true})
	}
	return groups, partial
}

func dropSoundCloudOnly(identity ResolvedArtistIdentity, releases []domain.MergedRelease) []domain.MergedRelease {
	if !identity.knownToACatalog() {
		return releases
	}
	kept := releases[:0]
	for _, r := range releases {
		if len(r.Providers) != 1 || !r.Providers[domain.ProviderSoundCloud] {
			kept = append(kept, r)
		}
	}
	return kept
}

func stampRecordType(r *domain.SearchResult, recordType domain.RecordType) {
	r.RecordType = recordType
}

package shell_test

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGetArtistContentService_GetTopTracks(t *testing.T) {
	sampleTracks := sampleTrackResults("The Weeknd", "Blinding Lights", "Save Your Tears", "Starboy")
	cases := contentCases(t, sampleTracks, "artist-42", "artist-err", func(fetch fetchContent) map[core.Provider]ports.ArtistContentProvider {
		return map[core.Provider]ports.ArtistContentProvider{
			core.ProviderDeezer: &memory.ArtistContentProvider{GetTopTracksFn: fetch},
		}
	})

	runContentCases(t, cases, func(t *testing.T, c contentCase[ports.ArtistContentProvider]) (*shell.ContentFetchResponse, error) {
		svc := searchtest.NewArtistContent(t, c.providers)
		return svc.GetTopTracks(t.Context(), c.providerName, c.externalID, nil, c.limit)
	})
}

func TestGetArtistContentService_AlbumListingsKeepsEachProvidersReleasesUnmerged(t *testing.T) {
	fetch := func(titles ...string) fetchContent {
		return func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return sampleTrackResults("Some Artist", titles...), nil
		}
	}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:  &memory.ArtistContentProvider{GetAlbumsFn: fetch("First Light")},
		core.ProviderSpotify: &memory.ArtistContentProvider{GetAlbumsFn: fetch("First Light", "Night Songs")},
	})

	listings, partial := svc.AlbumListings(t.Context(), core.ProviderDeezer, "d1", map[core.Provider]string{core.ProviderSpotify: "s1"})

	if partial || len(listings) != 2 || len(listings[0].Releases) != 1 || len(listings[1].Releases) != 2 {
		t.Errorf("listings = %+v partial = %v, want one unmerged listing per provider", listings, partial)
	}
}

func TestGetArtistContentService_ABackgroundLaneRefusalNeverCountsAgainstTheSharedBreaker(t *testing.T) {
	refusals := map[string]error{
		"no spare capacity": &url.Error{Op: "Get", URL: "https://api.example.invalid/artist", Err: outbound.ErrNoSpareCapacity},
		"host halted":       &url.Error{Op: "Get", URL: "https://api.example.invalid/artist", Err: outbound.ErrBackgroundHalted},
	}
	for name, refusal := range refusals {
		t.Run(name, func(t *testing.T) {
			breaker := shell.NewCircuitBreaker(clock.Now)
			refused := func(context.Context, core.Provider, string) ([]core.SearchResult, error) { return nil, refusal }
			svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
				core.ProviderDeezer: &memory.ArtistContentProvider{GetAlbumsFn: refused},
			}, searchtest.ArtistBreaker(breaker))

			for range 2 * shell.FailureThreshold {
				_, partial, err := svc.AlbumListingsOrError(t.Context(), core.ProviderDeezer, "d1", nil)
				if !partial || !errors.Is(err, outbound.ErrNoSpareCapacity) {
					t.Fatalf("partial = %v, err = %v, want a partial answer that names the lane refusal", partial, err)
				}
			}

			if _, ok := breaker.AllowRequest(t.Context(), core.ProviderDeezer); !ok {
				t.Error("the shared breaker is open after lane refusals, want it closed: a refusal by the background lane says nothing of the provider's health")
			}
		})
	}
}

func TestGetArtistContentService_AlbumListingsMarksAFailedProviderPartial(t *testing.T) {
	one := func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
		return sampleTrackResults("A", "One"), nil
	}
	failing := func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
		return nil, errors.New("provider down")
	}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:  &memory.ArtistContentProvider{GetAlbumsFn: one},
		core.ProviderSpotify: &memory.ArtistContentProvider{GetAlbumsFn: failing},
	})

	listings, partial := svc.AlbumListings(t.Context(), core.ProviderDeezer, "d1", map[core.Provider]string{core.ProviderSpotify: "s1"})

	if !partial || len(listings) != 1 {
		t.Errorf("listings = %+v partial = %v, want the deezer listing and a partial flag", listings, partial)
	}
}

type fetchContent = func(context.Context, core.Provider, string) ([]core.SearchResult, error)

type contentCase[P any] struct {
	name          string
	providerName  core.Provider
	externalID    string
	limit         int
	providers     map[core.Provider]P
	wantStatus    core.ProviderStatus
	wantItemCount int
}

func sampleTrackResults(subtitle string, titles ...string) []core.SearchResult {
	results := make([]core.SearchResult, 0, len(titles))
	for i, title := range titles {
		opts := []memory.ResultOption{memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: core.ProviderExternalID("t" + strconv.Itoa(i+1))}})}
		if subtitle != "" {
			opts = append(opts, memory.WithSubtitle(subtitle))
		}
		results = append(results, memory.NewResult(core.ResultKindTrack, title, opts...))
	}
	return results
}

func contentCases[P any](t *testing.T, sample []core.SearchResult, externalID, failingID string, providersFor func(fetchContent) map[core.Provider]P) []contentCase[P] {
	checked := func(_ context.Context, pn core.Provider, extID string) ([]core.SearchResult, error) {
		if pn != core.ProviderDeezer {
			t.Errorf("expected provider deezer, got %s", pn.String())
		}
		if extID != externalID {
			t.Errorf("expected externalID %s, got %s", externalID, extID)
		}
		return sample, nil
	}
	unchecked := func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
		return sample, nil
	}
	failing := func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
		return nil, errors.New("upstream failure")
	}
	return []contentCase[P]{
		{"valid provider returns results", core.ProviderDeezer, externalID, 0, providersFor(checked), core.ProviderStatusOK, len(sample)},
		{"unknown provider returns error status", core.ProviderSoundCloud, externalID, 0, map[core.Provider]P{}, core.ProviderStatusError, 0},
		{"provider error returns error status without propagating", core.ProviderDeezer, failingID, 0, providersFor(failing), core.ProviderStatusError, 0},
		{"limit truncates results", core.ProviderDeezer, externalID, 2, providersFor(unchecked), core.ProviderStatusOK, 2},
	}
}

func runContentCases[P any](t *testing.T, cases []contentCase[P], fetch func(t *testing.T, c contentCase[P]) (*shell.ContentFetchResponse, error)) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := fetch(t, tt)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Status != tt.wantStatus {
				t.Errorf("expected status %s, got %s", tt.wantStatus.String(), resp.Status.String())
			}
			if len(resp.Items) != tt.wantItemCount {
				t.Errorf("expected %d items, got %d", tt.wantItemCount, len(resp.Items))
			}
			if resp.ProviderName != tt.providerName {
				t.Errorf("expected provider name %q, got %q", tt.providerName, resp.ProviderName)
			}
		})
	}
}

func TestGetArtistContentService_GetAlbums(t *testing.T) {
	tests := []struct {
		name          string
		providerName  core.Provider
		externalID    string
		limit         int
		providers     map[core.Provider]ports.ArtistContentProvider
		wantStatus    core.ProviderStatus
		wantItemCount int
	}{
		{
			name:         "valid provider returns albums",
			providerName: core.ProviderDeezer,
			externalID:   "artist-42",
			limit:        0,
			providers: map[core.Provider]ports.ArtistContentProvider{
				core.ProviderDeezer: &memory.ArtistContentProvider{
					GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
						return []core.SearchResult{
							memory.NewResult(
								core.ResultKindAlbum,
								"After Hours",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a1"}}),
							),
							memory.NewResult(
								core.ResultKindAlbum,
								"Starboy",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a2"}}),
							),
						}, nil
					},
				},
			},
			wantStatus:    core.ProviderStatusOK,
			wantItemCount: 2,
		},
		{
			name:          "unknown provider returns error status",
			providerName:  core.ProviderSoundCloud,
			externalID:    "artist-42",
			limit:         0,
			providers:     map[core.Provider]ports.ArtistContentProvider{},
			wantStatus:    core.ProviderStatusError,
			wantItemCount: 0,
		},
		{
			name:         "dedup by normalized title keeps album with higher track_count",
			providerName: core.ProviderDeezer,
			externalID:   "artist-42",
			limit:        0,
			providers: map[core.Provider]ports.ArtistContentProvider{
				core.ProviderDeezer: &memory.ArtistContentProvider{
					GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
						return []core.SearchResult{
							memory.NewResult(
								core.ResultKindAlbum,
								"After Hours",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a1"}}),
								memory.WithTrackCount(14),
							),
							memory.NewResult(
								core.ResultKindAlbum,
								"After Hours (Deluxe)",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a2"}}),
								memory.WithTrackCount(18),
							),
							memory.NewResult(
								core.ResultKindAlbum,
								"Starboy",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a3"}}),
								memory.WithTrackCount(18),
							),
						}, nil
					},
				},
			},
			wantStatus:    core.ProviderStatusOK,
			wantItemCount: 2,
		},
		{
			name:         "dedup keeps higher track_count version",
			providerName: core.ProviderDeezer,
			externalID:   "artist-42",
			limit:        0,
			providers: map[core.Provider]ports.ArtistContentProvider{
				core.ProviderDeezer: &memory.ArtistContentProvider{
					GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
						return []core.SearchResult{
							memory.NewResult(
								core.ResultKindAlbum,
								"Dawn FM",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a1"}}),
								memory.WithTrackCount(10),
							),
							memory.NewResult(
								core.ResultKindAlbum,
								"Dawn FM (Alternate World)",
								memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: "a2"}}),
								memory.WithTrackCount(20),
							),
						}, nil
					},
				},
			},
			wantStatus:    core.ProviderStatusOK,
			wantItemCount: 1,
		},
		{
			name:         "provider error returns error status",
			providerName: core.ProviderDeezer,
			externalID:   "artist-err",
			limit:        0,
			providers: map[core.Provider]ports.ArtistContentProvider{
				core.ProviderDeezer: &memory.ArtistContentProvider{
					GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
						return nil, errors.New("api failure")
					},
				},
			},
			wantStatus:    core.ProviderStatusError,
			wantItemCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := searchtest.NewArtistContent(t, tt.providers)

			resp, err := svc.GetAlbums(t.Context(), tt.providerName, tt.externalID, nil, tt.limit)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.Status != tt.wantStatus {
				t.Errorf("expected status %s, got %s", tt.wantStatus.String(), resp.Status.String())
			}
			if len(resp.Items) != tt.wantItemCount {
				t.Errorf("expected %d items, got %d", tt.wantItemCount, len(resp.Items))
			}
		})
	}
}

func album(title, releaseDate, extID string) core.SearchResult {
	return memory.NewResult(
		core.ResultKindAlbum,
		title,
		memory.WithSources([]core.ProviderLink{{Provider: core.ProviderDeezer, ExternalID: core.ProviderExternalID(extID)}}),
		memory.WithReleaseDate(releaseDate),
	)
}

func TestGetArtistContentService_GetAlbums_OrderingAndYear(t *testing.T) {
	t.Run("sorts newest-first and normalizes year from release_date", func(t *testing.T) {
		providers := map[core.Provider]ports.ArtistContentProvider{
			core.ProviderDeezer: &memory.ArtistContentProvider{
				GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
					return []core.SearchResult{
						album("Older", "2016-09-09", "a1"),
						album("Newest", "2022-01-07", "a3"),
						album("Middle", "2020-03-20", "a2"),
					}, nil
				},
			},
		}
		svc := searchtest.NewArtistContent(t, providers)

		resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "artist-1", nil, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		wantOrder := []string{"Newest", "Middle", "Older"}
		wantYear := map[string]int{"Newest": 2022, "Middle": 2020, "Older": 2016}
		if len(resp.Items) != len(wantOrder) {
			t.Fatalf("expected %d items, got %d", len(wantOrder), len(resp.Items))
		}
		for i, want := range wantOrder {
			got := resp.Items[i]
			if got.Title != want {
				t.Errorf("position %d: expected %q, got %q", i, want, got.Title)
			}
			if got.Year != wantYear[want] {
				t.Errorf("%q: expected year %d, got %d", want, wantYear[want], got.Year)
			}
		}
	})
}

func TestGetArtistContentService_GetAlbums_LimitAndMissingDates(t *testing.T) {
	t.Run("albums with no date sort to the end", func(t *testing.T) {
		providers := map[core.Provider]ports.ArtistContentProvider{
			core.ProviderDeezer: &memory.ArtistContentProvider{
				GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
					return []core.SearchResult{
						album("NoDate", "", "a1"),
						album("Dated", "2019-05-01", "a2"),
					}, nil
				},
			},
		}
		svc := searchtest.NewArtistContent(t, providers)

		resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "artist-1", nil, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(resp.Items) != 2 || resp.Items[0].Title != "Dated" || resp.Items[1].Title != "NoDate" {
			t.Errorf("expected [Dated, NoDate], got %v", memory.AlbumTitles(resp.Items))
		}
	})

	t.Run("limit keeps the newest after sorting", func(t *testing.T) {
		providers := map[core.Provider]ports.ArtistContentProvider{
			core.ProviderDeezer: &memory.ArtistContentProvider{
				GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
					return []core.SearchResult{
						album("Old", "2010-01-01", "a1"),
						album("New", "2024-01-01", "a2"),
						album("Mid", "2017-01-01", "a3"),
					}, nil
				},
			},
		}
		svc := searchtest.NewArtistContent(t, providers)

		resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "artist-1", nil, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(resp.Items) != 2 || resp.Items[0].Title != "New" || resp.Items[1].Title != "Mid" {
			t.Errorf("expected [New, Mid], got %v", memory.AlbumTitles(resp.Items))
		}
	})
}

const fanOutFailedEvent = "artist_content.fanout.provider_failed"

func fanOutFailureRecords(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("unparseable log line %q: %v", line, err)
		}
		if rec["msg"] == fanOutFailedEvent {
			out = append(out, rec)
		}
	}
	return out
}

func TestIdentityFanOut_ProviderFailuresWarnOnceAtProductionLevel(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	leaky := &url.Error{Op: "Get", URL: "https://ws.audioscrobbler.com/2.0/?api_key=" + secret, Err: errors.New("connection refused")}
	for name, fetch := range identityContentFetchers {
		t.Run(name, func(t *testing.T) {
			svc := identityFanOutWithErr(t, func(pn core.Provider) error {
				if pn == core.ProviderTheAudioDB || pn == core.ProviderSpotify {
					return leaky
				}
				return nil
			})
			buf := memory.CaptureProductionLogs(t)

			if _, err := fetch(t.Context(), svc); err != nil {
				t.Fatalf("error = %v", err)
			}

			assertOneRedactedFailureSummary(t, buf, secret)
		})
	}
}

func assertOneRedactedFailureSummary(t *testing.T, buf *bytes.Buffer, secret string) {
	t.Helper()
	recs := fanOutFailureRecords(t, buf)
	if len(recs) != 1 {
		t.Fatalf("got %d %s records at Info level, want exactly 1 summary:\n%s", len(recs), fanOutFailedEvent, buf)
	}
	rec := recs[0]
	if rec["level"] != "WARN" {
		t.Errorf("level = %v, want WARN", rec["level"])
	}
	failed, _ := rec["failed"].(map[string]any)
	if len(failed) != 2 {
		t.Fatalf("failed = %v, want exactly theaudiodb and spotify", rec["failed"])
	}
	for _, pn := range []core.Provider{core.ProviderTheAudioDB, core.ProviderSpotify} {
		entry, _ := failed[pn.String()].(map[string]any)
		if entry["external_id"] != "id-"+pn.String() {
			t.Errorf("%s external_id = %v, want %q", pn, entry["external_id"], "id-"+pn.String())
		}
		if errText, _ := entry["error"].(string); !strings.Contains(errText, "connection refused") {
			t.Errorf("%s error = %q, want the provider's failure", pn, errText)
		}
	}
	if strings.Contains(buf.String(), secret) {
		t.Errorf("provider credential leaked into logs:\n%s", buf)
	}
}

func TestIdentityFanOut_NoFailureWarnWhenAllAnswer(t *testing.T) {
	svc := identityFanOutWithErr(t, func(core.Provider) error { return nil })
	buf := memory.CaptureProductionLogs(t)

	if _, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "id-deezer", nil, 10); err != nil {
		t.Fatalf("error = %v", err)
	}
	if recs := fanOutFailureRecords(t, buf); len(recs) != 0 {
		t.Errorf("got %d failure records, want none:\n%s", len(recs), buf)
	}
}

func TestIdentityFanOut_NoFailureWarnWhenCallerCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	svc := identityFanOutWithErr(t, func(pn core.Provider) error {
		if pn == core.ProviderDeezer {
			return nil
		}
		cancel()
		return context.Canceled
	})
	buf := memory.CaptureProductionLogs(t)

	if _, err := svc.GetTopTracks(ctx, core.ProviderDeezer, "id-deezer", nil, 10); err != nil {
		t.Fatalf("error = %v", err)
	}
	if recs := fanOutFailureRecords(t, buf); len(recs) != 0 {
		t.Errorf("got %d failure records for a cancelled request, want none:\n%s", len(recs), buf)
	}
}

func TestIdentityFanOut_NoFailureWarnForCircuitOpenSkip(t *testing.T) {
	cb := shell.NewCircuitBreaker(clock.Now)
	tripCircuit(t, cb, core.ProviderSpotify)
	svc := identityFanOutWithErr(t, func(core.Provider) error { return nil }, searchtest.ArtistBreaker(cb))
	buf := memory.CaptureProductionLogs(t)

	if _, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "id-deezer", nil, 10); err != nil {
		t.Fatalf("error = %v", err)
	}
	if recs := fanOutFailureRecords(t, buf); len(recs) != 0 {
		t.Errorf("got %d failure records for a circuit-open skip, want none:\n%s", len(recs), buf)
	}
}

func identityFanOutWithErr(t testing.TB, errFor func(core.Provider) error, opts ...searchtest.ArtistContentPart) *shell.GetArtistContentService {
	providers := make(map[core.Provider]ports.ArtistContentProvider, len(everyContentProvider))
	xref := make(map[core.Provider]string, len(everyContentProvider))
	for _, name := range everyContentProvider {
		xref[name] = "id-" + name.String()
		providers[name] = &memory.ArtistContentProvider{
			GetTopTracksFn: func(_ context.Context, pn core.Provider, id string) ([]core.SearchResult, error) {
				if err := errFor(pn); err != nil {
					return nil, err
				}
				return []core.SearchResult{memory.TrackFrom(pn, id, "Real Song", "Che")}, nil
			},
			GetAlbumsFn: func(_ context.Context, pn core.Provider, id string) ([]core.SearchResult, error) {
				if err := errFor(pn); err != nil {
					return nil, err
				}
				return []core.SearchResult{memory.AlbumFrom(pn, id, "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, nil
			},
		}
	}
	store := memory.FixedIdentity{MBID: "mbid-che", Xref: xref}
	return searchtest.NewArtistContent(t, providers, append(opts, searchtest.ArtistIdentity(store))...)
}

var everyContentProvider = []core.Provider{
	core.ProviderDeezer, core.ProviderMusicBrainz, core.ProviderSoundCloud,
	core.ProviderITunes, core.ProviderTheAudioDB,
	core.ProviderDiscogs, core.ProviderYouTube,
	core.ProviderAppleMusic, core.ProviderSpotify,
}

func identityFanOut(t testing.TB, fail func(core.Provider) bool, opts ...searchtest.ArtistContentPart) *shell.GetArtistContentService {
	return identityFanOutWithErr(t, func(pn core.Provider) error {
		if fail(pn) {
			return memory.ErrUpstreamDown
		}
		return nil
	}, opts...)
}

type contentFetcher func(context.Context, *shell.GetArtistContentService) (*shell.ContentFetchResponse, error)

var identityContentFetchers = map[string]contentFetcher{
	"top tracks": func(ctx context.Context, s *shell.GetArtistContentService) (*shell.ContentFetchResponse, error) {
		return s.GetTopTracks(ctx, core.ProviderDeezer, "id-deezer", nil, 10)
	},
	"albums": func(ctx context.Context, s *shell.GetArtistContentService) (*shell.ContentFetchResponse, error) {
		return s.GetAlbums(ctx, core.ProviderDeezer, "id-deezer", nil, 50)
	},
}

func TestIdentityFanOut_MostProvidersFailedReportsPartial(t *testing.T) {
	for name, fetch := range identityContentFetchers {
		t.Run(name, func(t *testing.T) {
			svc := identityFanOut(t, func(pn core.Provider) bool { return pn != core.ProviderDeezer })

			resp, err := fetch(t.Context(), svc)
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if resp.Status != core.ProviderStatusOK || len(resp.Items) != 1 {
				t.Fatalf("status = %s, items = %d, want ok with the one surviving provider's item", resp.Status, len(resp.Items))
			}
			if !resp.Partial {
				t.Errorf("partial = false, want true: %d of %d providers failed", len(everyContentProvider)-1, len(everyContentProvider))
			}
		})
	}
}

func TestIdentityFanOut_AllProvidersAnsweredIsNotPartial(t *testing.T) {
	for name, fetch := range identityContentFetchers {
		t.Run(name, func(t *testing.T) {
			resp, err := fetch(t.Context(), identityFanOut(t, func(core.Provider) bool { return false }))
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if len(resp.Items) == 0 || resp.Partial {
				t.Errorf("items = %d, partial = %v, want merged items and partial = false", len(resp.Items), resp.Partial)
			}
		})
	}
}

func TestIdentityFanOut_CircuitOpenProviderReportsPartial(t *testing.T) {
	cb := shell.NewCircuitBreaker(clock.Now)
	tripCircuit(t, cb, core.ProviderSpotify)
	svc := identityFanOut(t, func(core.Provider) bool { return false }, searchtest.ArtistBreaker(cb))

	resp, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "id-deezer", nil, 10)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if !resp.Partial {
		t.Error("partial = false, want true (spotify's circuit is open)")
	}
}

func TestIdentityFanOut_ProviderWithoutIDDoesNotMakePartial(t *testing.T) {
	answer := &memory.ArtistContentProvider{
		GetTopTracksFn: func(_ context.Context, pn core.Provider, id string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.TrackFrom(pn, id, "Real Song", "Che")}, nil
		},
	}
	unreachable := &memory.ArtistContentProvider{
		GetTopTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			t.Error("provider without a stored ID was called")
			return nil, memory.ErrUpstreamDown
		},
	}
	cb := shell.NewCircuitBreaker(clock.Now)
	tripCircuit(t, cb, core.ProviderYouTube)
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:  answer,
		core.ProviderDiscogs: unreachable,
		core.ProviderYouTube: unreachable,
	}, searchtest.ArtistIdentity(memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}), searchtest.ArtistBreaker(cb))

	resp, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "d1", nil, 10)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if len(resp.Items) != 1 || resp.Partial {
		t.Errorf("items = %d, partial = %v, want 1 item and partial = false", len(resp.Items), resp.Partial)
	}
}

func TestGetTopTracks_PanickingProviderIsContained(t *testing.T) {
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer: &memory.ArtistContentProvider{
			GetTopTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
				panic("deezer exploded")
			},
		},
		core.ProviderITunes: &memory.ArtistContentProvider{
			GetTopTracksFn: func(_ context.Context, provider core.Provider, id string) ([]core.SearchResult, error) {
				return []core.SearchResult{memory.TrackFrom(provider, id, "Track", "Artist")}, nil
			},
		},
	})
	known := map[core.Provider]string{core.ProviderDeezer: "dz", core.ProviderITunes: "it"}

	resp, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "dz", known, 10)
	if err != nil {
		t.Fatalf("error = %v", err)
	}

	if len(resp.Items) != 1 {
		t.Fatalf("items = %d, want 1 (the non-panicking provider's track)", len(resp.Items))
	}
	if !resp.Partial {
		t.Error("partial = false, want true (the panicking provider failed to answer)")
	}
}

func TestGetArtistContent_LaterPageFailureReportsPartial(t *testing.T) {
	truncated := &core.PartialResultError{Page: 2, Err: memory.ErrUpstreamDown}
	for name, fetch := range identityContentFetchers {
		t.Run("identity fan-out "+name, func(t *testing.T) {
			assertLaterPageFailureIsPartial(t, fetch, truncated)
		})
	}

	t.Run("single provider albums", func(t *testing.T) {
		svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
			core.ProviderDeezer: &memory.ArtistContentProvider{
				GetAlbumsFn: func(_ context.Context, pn core.Provider, id string) ([]core.SearchResult, error) {
					return []core.SearchResult{memory.AlbumFrom(pn, id, "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, truncated
				},
			},
		})
		resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "id-deezer", nil, 50)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if resp.Status != core.ProviderStatusOK || len(resp.Items) != 1 || !resp.Partial {
			t.Errorf("status = %s, items = %d, partial = %v, want ok, the page-0 item, partial", resp.Status, len(resp.Items), resp.Partial)
		}
	})
}

func assertLaterPageFailureIsPartial(t *testing.T, fetch contentFetcher, truncated error) {
	t.Helper()
	svc := identityFanOutWithErr(t, func(pn core.Provider) error {
		if pn == core.ProviderDeezer {
			return truncated
		}
		return nil
	})
	resp, err := fetch(t.Context(), svc)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if resp.Status != core.ProviderStatusOK || len(resp.Items) == 0 {
		t.Fatalf("status = %s, items = %d, want ok with the merged items", resp.Status, len(resp.Items))
	}
	if !resp.Partial {
		t.Error("partial = false, want true: a provider's later page failed")
	}
}

const artistBreakerTripsAfter = 5

func tripCircuit(t *testing.T, cb *shell.CircuitBreaker, provider core.Provider) {
	t.Helper()
	for range artistBreakerTripsAfter {
		cb.RecordFailure(t.Context(), provider, shell.Admission{})
	}
	if cb.GetStatus(provider) != core.ProviderStatusCircuitOpen {
		t.Fatalf("setup: %s circuit not open after %d failures", provider, artistBreakerTripsAfter)
	}
}

func TestGetAlbums_v2_bestOfMerge(t *testing.T) {
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return []core.SearchResult{
				memory.AlbumFrom(core.ProviderDeezer, "d-fl", "Fully Loaded",
					memory.WithReleaseDate("2026-04-01"), memory.WithImageURL("cover-dz"), memory.WithRecordType("ep")),
			}, nil
		},
	}
	itunes := &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return []core.SearchResult{
				memory.AlbumFrom(core.ProviderITunes, "i-fl", "Fully Loaded", memory.WithTrackCount(5)),
			}, nil
		},
	}
	store := memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1", "itunes": "i1"}}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer: deezer,
		core.ProviderITunes: itunes,
	}, searchtest.ArtistIdentity(store))

	resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("items = %d, want 1 (Fully Loaded, merged across Deezer and iTunes): %+v", len(resp.Items), resp.Items)
	}
	a := resp.Items[0]
	if a.Title != "Fully Loaded" {
		t.Fatalf("title = %q, want Fully Loaded", a.Title)
	}
	if a.Year != 2026 {
		t.Errorf("Year = %d, want 2026 (normalized from Deezer's date)", a.Year)
	}
	if a.TrackCount != 5 {
		t.Errorf("TrackCount = %d, want 5 (best-of from iTunes)", a.TrackCount)
	}
	if a.ImageURL != "cover-dz" {
		t.Errorf("ImageURL = %q, want cover-dz (best-of from Deezer)", a.ImageURL)
	}
	if rt := a.RecordType; rt != "ep" {
		t.Errorf("record_type = %q, want ep", rt)
	}
	if len(a.Sources) != 2 {
		t.Errorf("sources = %d, want 2 (deezer + itunes unioned)", len(a.Sources))
	}
}

func TestGetAlbums_v2_runsOnSeedWhenStoreHasNoBridge(t *testing.T) {
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, id string) ([]core.SearchResult, error) {
			if id != "399574001" {
				t.Errorf("deezer queried id %q, want the seed 399574001", id)
			}
			return []core.SearchResult{
				memory.AlbumFrom(core.ProviderDeezer, "d-rib", "REST IN BASS: ENCORE", memory.WithReleaseDate("2025-12-25"), memory.WithImageURL("c")),
			}, nil
		},
	}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: deezer}, searchtest.ArtistIdentity(memory.FixedIdentity{}))

	resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "399574001", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].Title != "REST IN BASS: ENCORE" {
		t.Fatalf("items = %+v, want just the id-verified ENCORE (V2 ran on seed)", resp.Items)
	}
}

func TestGetAlbums_v2_deterministicAcrossRuns(t *testing.T) {
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return []core.SearchResult{
				memory.AlbumFrom(core.ProviderDeezer, "d-fl", "Fully Loaded", memory.WithReleaseDate("2026-04-01")),
			}, nil
		},
	}
	itunes := &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return []core.SearchResult{
				memory.AlbumFrom(core.ProviderITunes, "i-fl", "FULLY LOADED", memory.WithTrackCount(5)),
			}, nil
		},
	}
	store := memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1", "itunes": "i1"}}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer: deezer,
		core.ProviderITunes: itunes,
	}, searchtest.ArtistIdentity(store))

	for i := 0; i < 25; i++ {
		resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
		if err != nil {
			t.Fatalf("run %d: GetAlbums error = %v", i, err)
		}
		if len(resp.Items) != 1 {
			t.Fatalf("run %d: items = %d, want 1 merged", i, len(resp.Items))
		}
		if got := resp.Items[0].Title; got != "Fully Loaded" {
			t.Fatalf("run %d: title = %q, want %q (Deezer is the canonical incumbent every run)", i, got, "Fully Loaded")
		}
	}
}

func failOnceThenEmptyProvider() *memory.ArtistContentProvider {
	var albumCalls, trackCalls int
	return &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			albumCalls++
			if albumCalls == 1 {
				return nil, errors.New("provider down")
			}
			return nil, nil
		},
		GetTopTracksFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			trackCalls++
			if trackCalls == 1 {
				return nil, errors.New("provider down")
			}
			return nil, nil
		},
	}
}

func fallbackPartialService(t testing.TB, p *memory.ArtistContentProvider) *shell.GetArtistContentService {
	store := memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}
	return searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: p}, searchtest.ArtistIdentity(store))
}

func TestGetAlbums_v2_fallbackKeepsPartialWhenIdentityFanOutFailed(t *testing.T) {
	resp, err := fallbackPartialService(t, failOnceThenEmptyProvider()).GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if !resp.Partial {
		t.Fatalf("Partial = false, want true after v2 failed with zero results")
	}
}

func TestGetTopTracks_v2_fallbackKeepsPartialWhenIdentityFanOutFailed(t *testing.T) {
	resp, err := fallbackPartialService(t, failOnceThenEmptyProvider()).GetTopTracks(t.Context(), core.ProviderDeezer, "d1", nil, 10)
	if err != nil {
		t.Fatalf("GetTopTracks error = %v", err)
	}
	if !resp.Partial {
		t.Fatalf("Partial = false, want true after v2 failed with zero results")
	}
}

func TestGetArtistContent_v2_fallbackNotPartialWhenNoProviderFailed(t *testing.T) {
	svc := fallbackPartialService(t, &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return nil, nil
		},
		GetTopTracksFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return nil, nil
		},
	})
	albums, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if albums.Partial {
		t.Errorf("GetAlbums Partial = true, want false when no provider failed")
	}
	tracks, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "d1", nil, 10)
	if err != nil {
		t.Fatalf("GetTopTracks error = %v", err)
	}
	if tracks.Partial {
		t.Errorf("GetTopTracks Partial = true, want false when no provider failed")
	}
}

func TestGetTopTracks_v2_corroboratedFirst(t *testing.T) {
	deezer := &memory.ArtistContentProvider{
		GetTopTracksFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return []core.SearchResult{
				memory.TrackFrom(core.ProviderDeezer, "d-real", "Real Song", "Che"),
				memory.TrackFrom(core.ProviderDeezer, "d-solo", "Solo", "Che"),
			}, nil
		},
	}
	itunes := &memory.ArtistContentProvider{
		GetTopTracksFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.TrackFrom(core.ProviderITunes, "i-real", "Real Song", "Che")}, nil
		},
	}
	store := memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1", "itunes": "i1"}}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer: deezer,
		core.ProviderITunes: itunes,
	}, searchtest.ArtistIdentity(store))

	resp, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "d1", nil, 10)
	if err != nil {
		t.Fatalf("GetTopTracks error = %v", err)
	}
	if len(resp.Items) != 2 {
		t.Fatalf("items = %d, want 2 merged", len(resp.Items))
	}
	if resp.Items[0].Title != "Real Song" {
		t.Errorf("first = %q, want Real Song (2-provider corroboration first)", resp.Items[0].Title)
	}
}

type artistContentArgs struct {
	providers   map[core.Provider]ports.ArtistContentProvider
	tracklists  map[core.Provider]ports.AlbumContentProvider
	identity    shell.ArtistIdentity
	anchoring   shell.Anchoring
	discography shell.DiscographyObserver
	breaker     *shell.CircuitBreaker
	facts       *shell.Facts
	models      *shell.ModelHolder
}

func completeArtistContentArgs() artistContentArgs {
	return artistContentArgs{
		providers:   map[core.Provider]ports.ArtistContentProvider{},
		tracklists:  map[core.Provider]ports.AlbumContentProvider{},
		identity:    shell.SeedPathIdentity{},
		anchoring:   shell.NoAnchoring{},
		discography: shell.NoDiscographyObserver{},
		breaker:     shell.NewCircuitBreaker(clock.Now),
		facts:       shell.AbsentFacts(),
		models:      shell.NewModelHolder(memory.SyntheticMatcher(), core.Votes{}),
	}
}

func (a artistContentArgs) build() (*shell.GetArtistContentService, error) {
	svc, err := shell.NewGetArtistContentService(a.providers, a.tracklists, a.identity, a.anchoring, a.discography, a.breaker, a.facts, a.models)
	return svc, errtest.Surface(err)
}

func TestNewGetArtistContentService_RefusesEveryMissingCollaborator(t *testing.T) {
	if _, err := completeArtistContentArgs().build(); err != nil {
		t.Fatalf("complete collaborators refused: %v", err)
	}
	cases := map[string]struct {
		without func(*artistContentArgs)
		named   string
	}{
		"providers":            {func(a *artistContentArgs) { a.providers = nil }, "providers"},
		"tracklist providers":  {func(a *artistContentArgs) { a.tracklists = nil }, "tracklist providers"},
		"identity":             {func(a *artistContentArgs) { a.identity = nil }, "artist identity"},
		"anchoring":            {func(a *artistContentArgs) { a.anchoring = nil }, "anchoring strategy"},
		"discography observer": {func(a *artistContentArgs) { a.discography = nil }, "discography observer"},
		"breaker":              {func(a *artistContentArgs) { a.breaker = nil }, "circuit breaker"},
		"facts":                {func(a *artistContentArgs) { a.facts = nil }, "facts service"},
		"models":               {func(a *artistContentArgs) { a.models = nil }, "model holder"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			args := completeArtistContentArgs()
			tc.without(&args)

			svc, err := args.build()

			if !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || svc != nil {
				t.Fatalf("svc = %v, err = %v, want artistpage.ErrCollaboratorRequired and no service", svc, err)
			}
			if !strings.Contains(err.Error(), tc.named) {
				t.Errorf("err = %q, want it to name %q", err, tc.named)
			}
		})
	}
}

func TestNewMusicBrainzAnchoring_RefusesEveryMissingCollaborator(t *testing.T) {
	if _, err := shell.NewMusicBrainzAnchoring(stubMBAnchor{}, nil); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "circuit breaker") {
		t.Errorf("without a breaker: err = %v, want artistpage.ErrCollaboratorRequired naming the circuit breaker", err)
	}
	if _, err := shell.NewMusicBrainzAnchoring(nil, shell.NewCircuitBreaker(clock.Now)); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "discography anchor") {
		t.Errorf("without an anchor: err = %v, want artistpage.ErrCollaboratorRequired naming the discography anchor", err)
	}
}

func TestNewDiscographyTelemetry_RefusesEveryMissingCollaborator(t *testing.T) {
	if _, err := shell.NewDiscographyTelemetry(nil, memory.NewTracker(t), clock.Now); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "event store") {
		t.Errorf("without an event store: err = %v, want artistpage.ErrCollaboratorRequired naming the event store", err)
	}
	if _, err := shell.NewDiscographyTelemetry(&memory.FakeEventStore{}, nil, clock.Now); !errors.Is(err, core.ErrArtistPageCollaboratorRequired) || !strings.Contains(err.Error(), "background tracker") {
		t.Errorf("without a tracker: err = %v, want artistpage.ErrCollaboratorRequired naming the background tracker", err)
	}
}

func TestNoAnchoring_LeavesTheAnswerAndTheBreakerUntouched(t *testing.T) {
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.AlbumFrom(core.ProviderDeezer, "d-fl", "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, nil
		},
		GetTopTracksFn: func(_ context.Context, pn core.Provider, id string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.TrackFrom(pn, id, "Real Song", "Che")}, nil
		},
	}
	identity := memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}
	breaker := shell.NewCircuitBreaker(clock.Now)
	before := breaker.Snapshot(core.ProviderMusicBrainz)
	svc, err := shell.NewGetArtistContentService(
		map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: deezer},
		map[core.Provider]ports.AlbumContentProvider{},
		identity, shell.NoAnchoring{}, shell.NoDiscographyObserver{}, breaker, shell.AbsentFacts(), shell.NewModelHolder(memory.SyntheticMatcher(), core.Votes{}))
	if err != nil {
		t.Fatalf("NewGetArtistContentService: %v", err)
	}

	for name, fetch := range identityContentFetchers {
		t.Run(name, func(t *testing.T) {
			resp, err := fetch(t.Context(), svc)
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if len(resp.Items) != 1 || resp.Partial {
				t.Errorf("items = %d, partial = %v, want the provider's one item and partial = false", len(resp.Items), resp.Partial)
			}
		})
	}
	if after := breaker.Snapshot(core.ProviderMusicBrainz); after != before {
		t.Errorf("MusicBrainz circuit = %+v after the fetches, want %+v: no anchor call may be recorded", after, before)
	}
}

type stubMBAnchor struct {
	titles []string
	err    error
}

func (a stubMBAnchor) ReleaseGroupTitles(context.Context, string) ([]string, error) {
	return a.titles, a.err
}

func anchoredAlbumsService(t testing.TB, anchor stubMBAnchor, extra ...searchtest.ArtistContentPart) *shell.GetArtistContentService {
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.AlbumFrom(core.ProviderDeezer, "d-fl", "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, nil
		},
	}
	opts := append([]searchtest.ArtistContentPart{
		searchtest.ArtistIdentity(memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}),
		searchtest.ArtistAnchor(anchor),
	}, extra...)
	return searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: deezer}, opts...)
}

func anchorFailedRecords(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("unparseable log line %q: %v", line, err)
		}
		if rec["msg"] == "artist_albums.mb_anchor_failed" {
			out = append(out, rec)
		}
	}
	return out
}

func TestGetAlbums_v2_anchorErrorShipsUnfilteredAlbumsAsPartialWithOneWarn(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	leaky := &url.Error{Op: "Get", URL: "https://musicbrainz.org/ws/2/?api_key=" + secret, Err: errors.New("connection refused")}
	openBreaker := shell.NewCircuitBreaker(clock.Now)
	for range artistBreakerTripsAfter {
		openBreaker.RecordFailure(t.Context(), core.ProviderMusicBrainz, shell.Admission{})
	}
	cases := map[string]*shell.GetArtistContentService{
		"anchor error": anchoredAlbumsService(t, stubMBAnchor{err: leaky}),
		"breaker open": anchoredAlbumsService(t, stubMBAnchor{titles: []string{"Fully Loaded"}}, searchtest.ArtistBreaker(openBreaker)),
	}
	for name, svc := range cases {
		t.Run(name, func(t *testing.T) {
			assertUnfilteredPartialWithOneWarn(t, svc, secret)
		})
	}
}

func assertUnfilteredPartialWithOneWarn(t *testing.T, svc *shell.GetArtistContentService, secret string) {
	t.Helper()
	buf := memory.CaptureProductionLogs(t)
	resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) != 1 || !resp.Partial {
		t.Fatalf("items = %d, partial = %v, want 1 unfiltered item and partial = true", len(resp.Items), resp.Partial)
	}
	recs := anchorFailedRecords(t, buf)
	if len(recs) != 1 || recs[0]["level"] != "WARN" || recs[0]["mbid"] != "mbid-che" {
		t.Fatalf("records = %v, want one WARN carrying mbid-che", recs)
	}
	if strings.Contains(buf.String(), secret) {
		t.Errorf("log leaked the secret: %s", buf.String())
	}
}

func TestGetAlbums_v2_anchorWithNoTitlesIsSilentNoOp(t *testing.T) {
	buf := memory.CaptureProductionLogs(t)
	resp, err := anchoredAlbumsService(t, stubMBAnchor{}).GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) != 1 || resp.Partial {
		t.Errorf("items = %d, partial = %v, want 1 item and partial = false", len(resp.Items), resp.Partial)
	}
	if recs := anchorFailedRecords(t, buf); len(recs) != 0 {
		t.Errorf("records = %v, want none", recs)
	}
}

func TestGetAlbums_v2_anchorErrorAfterCallerLeftIsSilent(t *testing.T) {
	buf := memory.CaptureProductionLogs(t)
	ctx, cancel := context.WithCancel(t.Context())
	svc := anchoredAlbumsService(t, stubMBAnchor{err: context.Canceled})
	cancel()
	resp, err := svc.GetAlbums(ctx, core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if resp.Partial && len(resp.Items) > 0 {
		t.Errorf("Partial = true with items, want the anchor failure not to set it")
	}
	if recs := anchorFailedRecords(t, buf); len(recs) != 0 {
		t.Errorf("records = %v, want none", recs)
	}
}

type funcMBAnchor func(ctx context.Context, mbid string) ([]string, error)

func (f funcMBAnchor) ReleaseGroupTitles(ctx context.Context, mbid string) ([]string, error) {
	return f(ctx, mbid)
}

func anchoredAlbumsServiceWith(t testing.TB, anchor ports.MusicBrainzDiscographyAnchor, extra ...searchtest.ArtistContentPart) *shell.GetArtistContentService {
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			return []core.SearchResult{memory.AlbumFrom(core.ProviderDeezer, "d-fl", "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, nil
		},
	}
	opts := append([]searchtest.ArtistContentPart{
		searchtest.ArtistIdentity(memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}),
		searchtest.ArtistAnchor(anchor),
	}, extra...)
	return searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: deezer}, opts...)
}

func TestGetAlbums_v2_callerLeavingDuringAnchorLookupIsSilentAndNotPartial(t *testing.T) {
	buf := memory.CaptureProductionLogs(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	anchorCalled := false
	svc := anchoredAlbumsServiceWith(t, funcMBAnchor(func(context.Context, string) ([]string, error) {
		anchorCalled = true
		cancel()
		return nil, context.Canceled
	}))
	resp, err := svc.GetAlbums(ctx, core.ProviderDeezer, "d1", nil, 50)
	if !anchorCalled {
		t.Fatalf("anchor was never consulted, the test did not reach the anchor path")
	}
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) == 0 {
		t.Fatalf("items = 0, want the provider's album so Partial is checked with items present")
	}
	if resp.Partial {
		t.Errorf("Partial = true with %d items, want false when the caller left before the anchor failed", len(resp.Items))
	}
	if recs := anchorFailedRecords(t, buf); len(recs) != 0 {
		t.Errorf("records = %v, want none after the caller left", recs)
	}
}

func TestGetAlbums_v2_callerDeadlinePassingDuringAnchorLookupIsSilent(t *testing.T) {
	buf := memory.CaptureProductionLogs(t)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	anchorCalled := false
	svc := anchoredAlbumsServiceWith(t, funcMBAnchor(func(context.Context, string) ([]string, error) {
		anchorCalled = true
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	resp, err := svc.GetAlbums(ctx, core.ProviderDeezer, "d1", nil, 50)
	if !anchorCalled {
		t.Fatalf("anchor was never consulted, the test did not reach the anchor path")
	}
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) == 0 {
		t.Fatalf("items = 0, want the provider's album so Partial is checked with items present")
	}
	if resp.Partial {
		t.Errorf("Partial = true with items, want false when the caller's own deadline passed")
	}
	if recs := anchorFailedRecords(t, buf); len(recs) != 0 {
		t.Errorf("records = %v, want none after the caller's deadline passed", recs)
	}
}

func TestGetAlbums_v2_anchorTimeoutWhileCallerStillWaitingIsPartialWithOneWarn(t *testing.T) {
	errs := map[string]error{
		"deadline exceeded":         context.DeadlineExceeded,
		"wrapped deadline exceeded": errors.Join(errors.New("mb flight"), context.DeadlineExceeded),
		"anchor's own cancel":       context.Canceled,
	}
	for name, anchorErr := range errs {
		t.Run(name, func(t *testing.T) {
			buf := memory.CaptureProductionLogs(t)
			svc := anchoredAlbumsServiceWith(t, funcMBAnchor(func(context.Context, string) ([]string, error) {
				return nil, anchorErr
			}))
			resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
			if err != nil {
				t.Fatalf("GetAlbums error = %v", err)
			}
			if len(resp.Items) != 1 || !resp.Partial {
				t.Fatalf("items = %d, partial = %v, want 1 unfiltered item and partial = true", len(resp.Items), resp.Partial)
			}
			recs := anchorFailedRecords(t, buf)
			if len(recs) != 1 || recs[0]["level"] != "WARN" || recs[0]["mbid"] != "mbid-che" {
				t.Fatalf("records = %v, want one WARN carrying mbid-che", recs)
			}
		})
	}
}

func TestGetAlbums_v2_openBreakerAndFailingAnchorWarnOnce(t *testing.T) {
	buf := memory.CaptureProductionLogs(t)
	openBreaker := shell.NewCircuitBreaker(clock.Now)
	for range artistBreakerTripsAfter {
		openBreaker.RecordFailure(t.Context(), core.ProviderMusicBrainz, shell.Admission{})
	}
	svc := anchoredAlbumsServiceWith(t, funcMBAnchor(func(context.Context, string) ([]string, error) {
		return nil, errors.New("mb unavailable")
	}), searchtest.ArtistBreaker(openBreaker))
	resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) != 1 || !resp.Partial {
		t.Fatalf("items = %d, partial = %v, want 1 unfiltered item and partial = true", len(resp.Items), resp.Partial)
	}
	recs := anchorFailedRecords(t, buf)
	if len(recs) != 1 || recs[0]["level"] != "WARN" || recs[0]["mbid"] != "mbid-che" {
		t.Fatalf("records = %v, want exactly one WARN carrying mbid-che", recs)
	}
}

func TestGetAlbums_v2_openBreakerAfterCallerLeftIsSilent(t *testing.T) {
	buf := memory.CaptureProductionLogs(t)
	openBreaker := shell.NewCircuitBreaker(clock.Now)
	for range artistBreakerTripsAfter {
		openBreaker.RecordFailure(t.Context(), core.ProviderMusicBrainz, shell.Admission{})
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	deezer := &memory.ArtistContentProvider{
		GetAlbumsFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			cancel()
			return []core.SearchResult{memory.AlbumFrom(core.ProviderDeezer, "d-fl", "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, nil
		},
	}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: deezer}, searchtest.ArtistIdentity(memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}), searchtest.ArtistAnchor(stubMBAnchor{titles: []string{"Fully Loaded"}}), searchtest.ArtistBreaker(openBreaker))
	resp, err := svc.GetAlbums(ctx, core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if len(resp.Items) == 0 {
		t.Fatalf("items = 0, want the provider's album so Partial is checked with items present")
	}
	if resp.Partial {
		t.Errorf("Partial = true with items, want false when the caller left")
	}
	if recs := anchorFailedRecords(t, buf); len(recs) != 0 {
		t.Errorf("records = %v, want none after the caller left", recs)
	}
}

func TestGetAlbums_v2_anchorFailureWarnCarriesNoSecretFromTheErrorURL(t *testing.T) {
	const secret = "s3cr3tVALUEfedcba9876543210"
	urls := map[string]string{
		"token query":         "https://musicbrainz.org/ws/2/release-group?artist=x&token=" + secret,
		"access_token query":  "https://musicbrainz.org/ws/2/release-group?access_token=" + secret + "&fmt=json",
		"client_secret query": "https://musicbrainz.org/ws/2/?client_secret=" + secret,
		"password query":      "https://musicbrainz.org/ws/2/?password=" + secret,
	}
	for name, u := range urls {
		t.Run(name, func(t *testing.T) {
			buf := memory.CaptureProductionLogs(t)
			leaky := &url.Error{Op: "Get", URL: u, Err: errors.New("i/o timeout")}
			resp, err := anchoredAlbumsService(t, stubMBAnchor{err: leaky}).GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
			if err != nil {
				t.Fatalf("GetAlbums error = %v", err)
			}
			if !resp.Partial {
				t.Fatalf("Partial = false, want true so the warn path ran")
			}
			if recs := anchorFailedRecords(t, buf); len(recs) != 1 {
				t.Fatalf("records = %v, want one warn", recs)
			}
			if strings.Contains(buf.String(), secret) {
				t.Errorf("log leaked the secret: %s", buf.String())
			}
		})
	}
}

func TestGetAlbums_v2_anchorFailureWarnCarriesNoBearerToken(t *testing.T) {
	const token = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.c2lnbmF0dXJl"
	buf := memory.CaptureProductionLogs(t)
	anchorErr := errors.New("mb anchor: 401 for request with Authorization: Bearer " + token)
	resp, err := anchoredAlbumsService(t, stubMBAnchor{err: anchorErr}).GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatalf("GetAlbums error = %v", err)
	}
	if !resp.Partial {
		t.Fatalf("Partial = false, want true so the warn path ran")
	}
	if strings.Contains(buf.String(), token) {
		t.Errorf("log leaked the bearer token: %s", buf.String())
	}
}

func albumsByID(t *testing.T, want string, albums ...core.SearchResult) *memory.ArtistContentProvider {
	t.Helper()
	return &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, id string) ([]core.SearchResult, error) {
			if id != want {
				t.Errorf("queried id %q, want %q", id, want)
			}
			return albums, nil
		},
	}
}

func TestGetAlbums_v2_asksEveryProviderTheSearchCardKnows(t *testing.T) {
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:  albumsByID(t, "d1", memory.AlbumFrom(core.ProviderDeezer, "d-rib", "REST IN BASS")),
		core.ProviderSpotify: albumsByID(t, "sp1", memory.AlbumFrom(core.ProviderSpotify, "s-rib", "REST IN BASS"), memory.AlbumFrom(core.ProviderSpotify, "s-fl", "Fully Loaded")),
	}, searchtest.ArtistIdentity(memory.FixedIdentity{}))

	resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", map[core.Provider]string{core.ProviderSpotify: "sp1"}, 50)
	if err != nil {
		t.Fatal(err)
	}

	if len(resp.Items) != 2 {
		t.Fatalf("items = %+v, want REST IN BASS and Fully Loaded", resp.Items)
	}
	for _, a := range resp.Items {
		if a.Title == "REST IN BASS" && len(a.Sources) != 2 {
			t.Errorf("REST IN BASS sources = %+v, want Deezer and Spotify", a.Sources)
		}
	}
}

func TestGetAlbums_v2_savedIdentityWinsOverTheSearchCard(t *testing.T) {
	store := memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"spotify": "sp-saved"}}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:  albumsByID(t, "d1", memory.AlbumFrom(core.ProviderDeezer, "d-rib", "REST IN BASS")),
		core.ProviderSpotify: albumsByID(t, "sp-saved", memory.AlbumFrom(core.ProviderSpotify, "s-rib", "REST IN BASS")),
	}, searchtest.ArtistIdentity(store))

	if _, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", map[core.Provider]string{core.ProviderSpotify: "sp-card"}, 50); err != nil {
		t.Fatal(err)
	}
}

func TestGetAlbums_v2_dropsSoundCloudOnlyReleasesWhenACatalogKnowsTheArtist(t *testing.T) {
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:     albumsByID(t, "d1", memory.AlbumFrom(core.ProviderDeezer, "d-nv", "Nevermind")),
		core.ProviderSoundCloud: albumsByID(t, "sc1", memory.AlbumFrom(core.ProviderSoundCloud, "sc-nv", "Nevermind"), memory.AlbumFrom(core.ProviderSoundCloud, "sc-rc", "Rainbow Chaser")),
	}, searchtest.ArtistIdentity(memory.FixedIdentity{}))

	resp, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", map[core.Provider]string{core.ProviderSoundCloud: "sc1"}, 50)
	if err != nil {
		t.Fatal(err)
	}

	if len(resp.Items) != 1 || resp.Items[0].Title != "Nevermind" {
		t.Fatalf("items = %+v, want only Nevermind (Rainbow Chaser is on SoundCloud only)", resp.Items)
	}
}

func TestGetAlbums_v2_keepsSoundCloudReleasesForAnArtistOnlyOnSoundCloud(t *testing.T) {
	calls := 0
	soundcloud := &memory.ArtistContentProvider{
		GetAlbumsFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
			calls++
			return []core.SearchResult{memory.AlbumFrom(core.ProviderSoundCloud, "sc-tape", "First Tape")}, nil
		},
	}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderSoundCloud: soundcloud,
	}, searchtest.ArtistIdentity(memory.FixedIdentity{}))

	resp, err := svc.GetAlbums(t.Context(), core.ProviderSoundCloud, "sc1", map[core.Provider]string{core.ProviderYouTube: "yt1"}, 50)
	if err != nil {
		t.Fatal(err)
	}

	if len(resp.Items) != 1 {
		t.Fatalf("items = %+v, want the SoundCloud tape kept", resp.Items)
	}
	if calls != 1 {
		t.Errorf("SoundCloud asked %d times, want once (kept on the first pass, no fallback)", calls)
	}
}

func TestGetTopTracks_v2_dropsSoundCloudOnlyTracksWhenACatalogKnowsTheArtist(t *testing.T) {
	topTracks := func(tracks ...core.SearchResult) *memory.ArtistContentProvider {
		return &memory.ArtistContentProvider{
			GetTopTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
				return tracks, nil
			},
		}
	}
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{
		core.ProviderDeezer:     topTracks(memory.TrackFrom(core.ProviderDeezer, "d-l", "Lithium", "Nirvana")),
		core.ProviderSoundCloud: topTracks(memory.TrackFrom(core.ProviderSoundCloud, "sc-r", "Rainbow Chaser", "Nirvana")),
	}, searchtest.ArtistIdentity(memory.FixedIdentity{}))

	resp, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "d1", map[core.Provider]string{core.ProviderSoundCloud: "sc1"}, 5)
	if err != nil {
		t.Fatal(err)
	}

	if len(resp.Items) != 1 || resp.Items[0].Title != "Lithium" {
		t.Fatalf("items = %+v, want only Lithium", resp.Items)
	}
}

func countingEmptyProvider(albumCalls, trackCalls *int) *memory.ArtistContentProvider {
	return &memory.ArtistContentProvider{
		GetAlbumsFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			*albumCalls++
			return nil, nil
		},
		GetTopTracksFn: func(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
			*trackCalls++
			return nil, nil
		},
	}
}

func TestGetArtistContent_v2_anEmptyAnswerIsNotFoundWithoutAskingAgain(t *testing.T) {
	var albumCalls, trackCalls int
	svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: countingEmptyProvider(&albumCalls, &trackCalls)}, searchtest.ArtistIdentity(memory.FixedIdentity{}))

	albums, err := svc.GetAlbums(t.Context(), core.ProviderDeezer, "d1", nil, 50)
	if err != nil {
		t.Fatal(err)
	}
	tracks, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "d1", nil, 10)
	if err != nil {
		t.Fatal(err)
	}

	if len(albums.Items) != 0 || len(tracks.Items) != 0 {
		t.Errorf("albums = %+v, tracks = %+v, want none", albums.Items, tracks.Items)
	}
	if albumCalls != 1 || trackCalls != 1 {
		t.Errorf("Deezer asked %d times for albums and %d for top tracks, want once each", albumCalls, trackCalls)
	}
}

func cheMBTitles() []string {
	titles := make([]string, 0, 30)
	for i := 1; i <= 30; i++ {
		titles = append(titles, "che "+strings.Repeat("i", i))
	}
	return titles
}

func mixedDeezerPage(mbTitles []string) []core.SearchResult {
	page := make([]core.SearchResult, 0, 24)
	for i := 1; i <= 20; i++ {
		page = append(page, memory.AlbumFrom(core.ProviderDeezer, "d-o"+strings.Repeat("i", i), "other "+strings.Repeat("i", i)))
	}
	return append(page, cleanDeezerPage(mbTitles[:4])...)
}

func cleanDeezerPage(mbTitles []string) []core.SearchResult {
	page := make([]core.SearchResult, 0, len(mbTitles))
	for _, title := range mbTitles {
		page = append(page, memory.AlbumFrom(core.ProviderDeezer, "d-"+title, title))
	}
	return page
}

func deezerOnlyTracks() []core.SearchResult {
	wtf := memory.TrackFrom(core.ProviderDeezer, "d-wtf", "wtf", "Che")
	wtf.Album = "other i"
	hugo := memory.TrackFrom(core.ProviderDeezer, "d-hugo", "hugo", "Che")
	hugo.Album = "other ii"
	return []core.SearchResult{wtf, hugo}
}

func TestGetTopTracks_v2_mixedDeezerPageTracksAreFilteredAgainstMB(t *testing.T) {
	mbTitles := cheMBTitles()
	mixedPage := func() []core.SearchResult { return mixedDeezerPage(mbTitles) }
	cleanPage := func() []core.SearchResult { return cleanDeezerPage(mbTitles[:10]) }
	deezerOnly := deezerOnlyTracks
	tests := []struct {
		name   string
		albums []core.SearchResult
		anchor stubMBAnchor
		want   []string
	}{
		{"mixed page drops its deezer-only tracks", mixedPage(), stubMBAnchor{titles: mbTitles}, []string{}},
		{"clean page keeps every track", cleanPage(), stubMBAnchor{titles: mbTitles}, []string{"wtf", "hugo"}},
		{"MB error returns the tracks unfiltered", mixedPage(), stubMBAnchor{err: errors.New("musicbrainz down")}, []string{"wtf", "hugo"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deezer := &memory.ArtistContentProvider{
				GetAlbumsFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
					return tc.albums, nil
				},
				GetTopTracksFn: func(context.Context, core.Provider, string) ([]core.SearchResult, error) {
					return deezerOnly(), nil
				},
			}
			svc := searchtest.NewArtistContent(t, map[core.Provider]ports.ArtistContentProvider{core.ProviderDeezer: deezer}, searchtest.ArtistIdentity(memory.FixedIdentity{MBID: "mbid-che", Xref: map[core.Provider]string{"deezer": "d1"}}), searchtest.ArtistAnchor(tc.anchor))

			resp, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "d1", nil, 10)
			if err != nil {
				t.Fatalf("GetTopTracks error = %v", err)
			}

			got := make([]string, 0, len(resp.Items))
			for _, r := range resp.Items {
				got = append(got, r.Title)
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("tracks = %v, want %v", got, tc.want)
			}
		})
	}
}

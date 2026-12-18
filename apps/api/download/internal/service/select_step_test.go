package service_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"strings"
	"testing"
)

const noCandidatePassed = "no candidates passed matching gates"

func blindingLightsRef() service.TrackRef {
	return service.TrackRef{Title: "Blinding Lights", Artist: "The Weeknd", CatalogDuration: music.KnownTrackLength(200)}
}

func TestSelectStep_Execute(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []domain.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=topic111111",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithDuration(200),
		downloadtest.WithCategories([]string{"Music"}),
		downloadtest.WithViewCount(10_000_000),
	)}}
	ac := &service.AcquisitionContext{Track: blindingLightsRef()}

	err := runPipeline(t.Context(), service.NewSourceRegistry(source), ac)

	if step := failedStep(t, err).Step; step == "search" || step == "select" {
		t.Fatalf("err = %v, want the pipeline past select", err)
	}
	if ac.Selected == nil || ac.Selected.URL != "https://youtube.com/watch?v=topic111111" {
		t.Errorf("Selected = %+v, want %q", ac.Selected, "https://youtube.com/watch?v=topic111111")
	}
}

func TestSelectStep_Execute_AllCandidatesBelowThreshold(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []domain.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=cook1111111",
		downloadtest.WithTitle("Cooking Tutorial Episode 47"),
		downloadtest.WithChannel("CookingChannel"),
		downloadtest.WithDuration(200),
		downloadtest.WithCategories([]string{"Howto & Style"}),
		downloadtest.WithViewCount(50_000),
	)}}

	err := runPipeline(t.Context(), service.NewSourceRegistry(source), &service.AcquisitionContext{Track: blindingLightsRef()})

	step := failedStep(t, err)
	if step.Step != "select" || step.Err.Error() != noCandidatePassed {
		t.Errorf("err = %v, want select failing with %q", err, noCandidatePassed)
	}
}

func TestSelectStep_Name(t *testing.T) {
	if got := service.NewSelectStep().Name(); got != "select" {
		t.Errorf("Name() = %q, want %q", got, "select")
	}
}

var (
	rejectedCandidate = downloadtest.Candidate(
		"https://example.com/cook",
		downloadtest.WithTitle("Cooking Tutorial Episode 47"),
		downloadtest.WithChannel("CookingChannel"),
		downloadtest.WithDuration(20),
	)
	matchingCandidate = downloadtest.Candidate(
		"https://example.com/match",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithDuration(200),
	)
)

func searchOutageThenSelect(t *testing.T, down, healthy *searchSource) error {
	t.Helper()
	err := runPipeline(t.Context(), service.NewSourceRegistry(down, healthy), &service.AcquisitionContext{Track: blindingLightsRef()})
	if step := failedStep(t, err).Step; step != "select" {
		t.Fatalf("err = %v, want a select error", err)
	}
	return err
}

func healthyButRejected() *searchSource {
	return &searchSource{name: "healthy", found: []domain.AudioCandidate{rejectedCandidate}}
}

func TestSelectStep_SearchOutageWithAllRejected_IsTransient(t *testing.T) {
	err := searchOutageThenSelect(t, throttled(), healthyButRejected())

	if !domain.IsSourceUnavailable(err) || service.FailureCodeOf(err) != string(music.FailureSourceUnavailable) {
		t.Fatalf("err = %v, want a transient source-unavailable failure", err)
	}
}

func TestSearchStep_OutageWithOnlyStoredFileMatch_IsSourceUnavailable(t *testing.T) {
	healthy := &searchSource{name: "healthy", found: []domain.AudioCandidate{matchingCandidate}}
	ac := &service.AcquisitionContext{
		Track:   blindingLightsRef(),
		Replace: service.ReplaceState{ExcludeKeys: []string{domain.SourceKey(matchingCandidate.URL)}},
	}

	err := runPipeline(t.Context(), service.NewSourceRegistry(throttled(), healthy), ac)

	if failedStep(t, err).Step != "search" || !domain.IsSourceUnavailable(err) {
		t.Fatalf("err = %v, want search failing as source-unavailable", err)
	}
}

func TestSelectStep_PlainSourceErrorWithAllRejected_StaysPermanent(t *testing.T) {
	err := searchOutageThenSelect(t, &searchSource{name: "down", err: errors.New("exit 1")}, healthyButRejected())

	if domain.IsSourceUnavailable(err) || service.FailureCodeOf(err) != string(music.FailureNoMatchFound) {
		t.Fatalf("err = %v, want a permanent failure", err)
	}
}

func TestSelectStep_HealthyNoCandidates_StaysNoMatchFound(t *testing.T) {
	err := searchOutageThenSelect(t, &searchSource{name: "quiet"}, healthyButRejected())

	if got := failedStep(t, err).Err.Error(); got != noCandidatePassed {
		t.Errorf("error = %q", got)
	}
	if got := service.FailureCodeOf(err); got != "no_match_found" || domain.IsSourceUnavailable(err) {
		t.Errorf("failure code = %q, want permanent no_match_found", got)
	}
}

func TestSelectStep_OutageDoesNotLeakIntoTheNextRun(t *testing.T) {
	_ = searchOutageThenSelect(t, throttled(), healthyButRejected())

	err := searchOutageThenSelect(t, &searchSource{name: "quiet"}, healthyButRejected())

	if domain.IsSourceUnavailable(err) {
		t.Fatalf("err = %v, want a permanent failure on the next run", err)
	}
}

func TestSelectStep_LogsOneEvaluationPerScoredCandidate(t *testing.T) {
	buf := logging.CaptureJSON(t, slog.LevelInfo)
	scored := downloadtest.Candidate(
		"https://youtube.com/watch?v=scored11111",
		downloadtest.WithSource("youtube"),
		downloadtest.WithTitle("Song"),
		downloadtest.WithChannel("Artist"),
		downloadtest.WithDuration(200),
		downloadtest.WithViewCount(50),
		downloadtest.WithCategories([]string{"Music"}),
	)
	topic := scored
	topic.Channel = "Artist - Topic"
	topic.URL = "https://youtube.com/watch?v=topic111111"
	drm := downloadtest.Candidate(
		"sc:drm",
		downloadtest.WithTitle("Song"),
		downloadtest.WithUnplayable(domain.UnplayableDRM),
	)
	ac := &service.AcquisitionContext{Track: service.TrackRef{ID: ids.TrackIdFromUUID(idstest.Named("t1")), Title: "Song (feat. Guest)", Artist: "Artist", CatalogDuration: music.KnownTrackLength(200)}}
	searched, err := service.NewSearchStep(downloadtest.PlainFinder(&fakeAudioSearcher{searchResults: []domain.AudioCandidate{scored, topic, drm}})).Execute(t.Context(), ac, service.PipelineStart{})
	if err != nil {
		t.Fatalf("search Execute() = %v", err)
	}
	buf.Reset()

	_, err = service.NewSelectStep().Execute(t.Context(), ac, searched)
	if err != nil {
		t.Fatalf("Execute() = %v, want the scored candidate selected", err)
	}

	byChannel := evaluationsByChannel(t, buf.String())
	if len(byChannel) != 2 {
		t.Fatalf("logged evaluations for %d channels, want 2 (the DRM candidate is refused before scoring)", len(byChannel))
	}
	common := map[string]any{
		"track_id": idstest.Named("t1").String(), "source": "youtube", "candidate_title": "Song",
		"candidate_duration": float64(200), "candidate_views": float64(50),
		"qualifier_distance": float64(0), "artist_match": true, "feature_match": false,
		"explicit": false, "track_artist": "Artist",
	}
	for channel, isTopic := range map[string]bool{"Artist": false, "Artist - Topic": true} {
		want := maps.Clone(common)
		want["is_topic"] = isTopic
		requireRecordHolds(t, channel, byChannel[channel], want)
		requireRecordNumbers(t, channel, byChannel[channel], "identity_score", "metadata_rank")
	}
}

func evaluationsByChannel(t *testing.T, logs string) map[string]map[string]any {
	t.Helper()
	byChannel := map[string]map[string]any{}
	for line := range strings.Lines(logs) {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("unparseable log line %q: %v", line, err)
		}
		if record["msg"] == "candidate_evaluated" {
			byChannel[record["candidate_channel"].(string)] = record
		}
	}
	return byChannel
}

func requireRecordHolds(t *testing.T, channel string, record, want map[string]any) {
	t.Helper()
	for k, v := range want {
		if record[k] != v {
			t.Errorf("%s: %s = %v, want %v", channel, k, record[k], v)
		}
	}
}

func requireRecordNumbers(t *testing.T, channel string, record map[string]any, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if _, ok := record[k].(float64); !ok {
			t.Errorf("%s: %s = %v, want a number", channel, k, record[k])
		}
	}
}

func TestSearchStep_FirstTierHoldingOnlyTheStoredFileStillOpensTheFallbackTier(t *testing.T) {
	storedArtTrack := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=TB0z2HVFxEE",
		downloadtest.WithTitle("Phone (Interlude)"),
		downloadtest.WithDuration(112),
		downloadtest.WithKind(domain.KindArtTrack),
		downloadtest.WithArtists([]string{"SLAYR"}),
	)
	first := &searchSource{name: "ytmsearch", found: []domain.AudioCandidate{storedArtTrack}}
	fallback := &searchSource{name: "ytdlp"}
	ac := &service.AcquisitionContext{
		Track:   service.TrackRef{Title: "Phone (Interlude)", Artist: "SLAYR", CatalogDuration: music.KnownTrackLength(128)},
		Replace: service.ReplaceState{ExcludeKeys: []string{domain.SourceKey(storedArtTrack.URL)}},
	}

	_ = runPipeline(t.Context(), service.NewSourceRegistryWithFallback([]ports.AudioSource{first}, []ports.AudioSource{fallback}), ac)

	seen := fallback.seen()
	if len(seen) != 1 || seen[0].Tier != domain.TierFallbackOnly {
		t.Fatalf("fallback requests = %+v, want one fallback-only search after the first tier held only the stored file", seen)
	}
}

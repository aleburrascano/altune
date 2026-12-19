package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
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

func blindingLightsRef() pipeline.TrackRef {
	return pipeline.TrackRef{Title: "Blinding Lights", Artist: "The Weeknd", CatalogDuration: music.KnownTrackLength(200)}
}

func TestSelectStep_Execute(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=topic111111",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithDuration(200),
		downloadtest.WithCategories([]string{"Music"}),
		downloadtest.WithViewCount(10_000_000),
	)}}
	ac := &pipeline.AcquisitionContext{Track: blindingLightsRef()}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)

	if step := failedStep(t, err).Step; step == "search" || step == "select" {
		t.Fatalf("err = %v, want the pipeline past select", err)
	}
	if ac.Selected == nil || ac.Selected.URL != "https://youtube.com/watch?v=topic111111" {
		t.Errorf("Selected = %+v, want %q", ac.Selected, "https://youtube.com/watch?v=topic111111")
	}
}

func TestSelectStep_Execute_AllCandidatesBelowThreshold(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=cook1111111",
		downloadtest.WithTitle("Cooking Tutorial Episode 47"),
		downloadtest.WithChannel("CookingChannel"),
		downloadtest.WithDuration(200),
		downloadtest.WithCategories([]string{"Howto & Style"}),
		downloadtest.WithViewCount(50_000),
	)}}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(source), &pipeline.AcquisitionContext{Track: blindingLightsRef()})

	step := failedStep(t, err)
	if step.Step != "select" || step.Err.Error() != noCandidatePassed {
		t.Errorf("err = %v, want select failing with %q", err, noCandidatePassed)
	}
}

func TestSelectStep_Name(t *testing.T) {
	if got := pipeline.NewSelectStep().Name(); got != "select" {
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
	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(down, healthy), &pipeline.AcquisitionContext{Track: blindingLightsRef()})
	if step := failedStep(t, err).Step; step != "select" {
		t.Fatalf("err = %v, want a select error", err)
	}
	return err
}

func healthyButRejected() *searchSource {
	return &searchSource{name: "healthy", found: []core.AudioCandidate{rejectedCandidate}}
}

func TestSelectStep_SearchOutageWithAllRejected_IsTransient(t *testing.T) {
	err := searchOutageThenSelect(t, throttled(), healthyButRejected())

	if !core.IsSourceUnavailable(err) || pipeline.FailureCodeOf(err) != string(music.FailureSourceUnavailable) {
		t.Fatalf("err = %v, want a transient source-unavailable failure", err)
	}
}

func TestSelectStep_PlainSourceErrorWithAllRejected_StaysPermanent(t *testing.T) {
	err := searchOutageThenSelect(t, &searchSource{name: "down", err: errors.New("exit 1")}, healthyButRejected())

	if core.IsSourceUnavailable(err) || pipeline.FailureCodeOf(err) != string(music.FailureNoMatchFound) {
		t.Fatalf("err = %v, want a permanent failure", err)
	}
}

func TestSelectStep_HealthyNoCandidates_StaysNoMatchFound(t *testing.T) {
	err := searchOutageThenSelect(t, &searchSource{name: "quiet"}, healthyButRejected())

	if got := failedStep(t, err).Err.Error(); got != noCandidatePassed {
		t.Errorf("error = %q", got)
	}
	if got := pipeline.FailureCodeOf(err); got != "no_match_found" || core.IsSourceUnavailable(err) {
		t.Errorf("failure code = %q, want permanent no_match_found", got)
	}
}

func TestSelectStep_OutageDoesNotLeakIntoTheNextRun(t *testing.T) {
	_ = searchOutageThenSelect(t, throttled(), healthyButRejected())

	err := searchOutageThenSelect(t, &searchSource{name: "quiet"}, healthyButRejected())

	if core.IsSourceUnavailable(err) {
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
	downloadtest.WithChannel("Artist - Topic")(&topic)
	topic.URL, topic.SourceKey = "https://youtube.com/watch?v=topic111111", "youtube:topic111111"
	drm := downloadtest.Candidate(
		"sc:drm",
		downloadtest.WithTitle("Song"),
		downloadtest.WithUnplayable(core.UnplayableDRM),
	)
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{ID: ids.TrackIdFromUUID(idstest.Named("t1")), Title: "Song (feat. Guest)", Artist: "Artist", CatalogDuration: music.KnownTrackLength(200)}}
	searched, err := pipeline.NewSearchStep(downloadtest.PlainFinder(&downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{scored, topic, drm}})).Execute(t.Context(), ac, pipeline.PipelineStart{})
	if err != nil {
		t.Fatalf("search Execute() = %v", err)
	}
	buf.Reset()

	_, err = pipeline.NewSelectStep().Execute(t.Context(), ac, searched)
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

func TestSelect_SymbolOnlyArtistDoesNotRescueUnrelatedCandidate(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{downloadtest.Candidate(
		"yt:cooking",
		downloadtest.WithTitle("Completely Unrelated Cooking Show Full Episode Forty Seven Nonsense"),
		downloadtest.WithChannel("CookingChannel"),
	)}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Must Be the Moon", Artist: "!!!", CatalogDuration: music.KnownTrackLength(253)}}

	err := runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)

	if step := failedStep(t, err).Step; step != "select" {
		t.Fatalf("err = %v, want the unrelated candidate to stay gated at select", err)
	}
	if len(ac.Rejections) != 1 || ac.Rejections[0].Stage != pipeline.RejectIdentity || ac.Rejections[0].URL != "yt:cooking" {
		t.Fatalf("rejections = %v, want one identity rejection for yt:cooking", ac.Rejections)
	}
}

func TestSelect_PrefersTheTopicUploadOverCoversAndUnrelatedVideos(t *testing.T) {
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{
		downloadtest.Candidate(
			"yt:official",
			downloadtest.WithTitle("The Weeknd - Blinding Lights (Official Video)"),
			downloadtest.WithChannel("TheWeekndVEVO"),
			downloadtest.WithDuration(203),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(3_000_000_000),
		),
		downloadtest.Candidate(
			"yt:topic",
			downloadtest.WithTitle("Blinding Lights"),
			downloadtest.WithChannel("The Weeknd - Topic"),
			downloadtest.WithDuration(200),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(50_000_000),
		),
		downloadtest.Candidate(
			"yt:cover",
			downloadtest.WithTitle("Blinding Lights (Piano Cover)"),
			downloadtest.WithChannel("Piano Tutorials"),
			downloadtest.WithDuration(195),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithViewCount(5_000_000),
		),
		downloadtest.Candidate(
			"yt:podcast",
			downloadtest.WithTitle("Random Podcast Episode"),
			downloadtest.WithChannel("PodcastGuy"),
			downloadtest.WithDuration(3600),
			downloadtest.WithCategories([]string{"Education"}),
			downloadtest.WithViewCount(100_000),
		),
	}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		Title: "Blinding Lights", Artist: "The Weeknd", CatalogDuration: music.KnownTrackLength(200), ISRC: "USUM71922973",
	}}

	_ = runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)

	if ac.Selected == nil || ac.Selected.URL != "yt:topic" {
		t.Fatalf("Selected = %+v, want the Topic channel upload", ac.Selected)
	}
}

func TestSelect_RescuesLowIdentityOnTheArtistChannel(t *testing.T) {
	master := "https://www.youtube.com/watch?v=masterAAAAA"

	ac := cuttingCrewRunOffered(t, downloadtest.Candidate(
		master,
		downloadtest.WithTitle("I've Been In Love Before HQ Stereo Remaster Full Length Version 1986 Special"),
		downloadtest.WithChannel("Cutting Crew - Topic"),
	))

	if len(ac.Ranked) != 1 || ac.Ranked[0].URL != master {
		t.Fatalf("artist-channel candidate was dropped by the identity gate: ranked=%v", ac.Ranked)
	}
	for _, r := range ac.Rejections {
		if r.Stage != pipeline.RejectDownload {
			t.Errorf("a rescued candidate must not be recorded as rejected by ranking, only by the refused fetch after it: %v", ac.Rejections)
		}
	}
}

func TestSelect_DropsAndRecordsForeignLowIdentity(t *testing.T) {
	cooking := "https://www.youtube.com/watch?v=cookingAAAA"

	ac := cuttingCrewRunOffered(t, downloadtest.Candidate(
		cooking,
		downloadtest.WithTitle("Completely Unrelated Cooking Show Full Episode Forty Seven Nonsense"),
		downloadtest.WithChannel("CookingChannel"),
	))

	if len(ac.Ranked) != 0 {
		t.Fatalf("an unrelated candidate must stay gated: ranked=%v", ac.Ranked)
	}
	if len(ac.Rejections) != 1 || ac.Rejections[0].Stage != pipeline.RejectIdentity || ac.Rejections[0].URL != cooking {
		t.Fatalf("expected one identity rejection for %s, got %v", cooking, ac.Rejections)
	}
	if !strings.Contains(ac.Rejections[0].Reason, "below threshold") {
		t.Errorf("rejection reason should explain the identity gate: %q", ac.Rejections[0].Reason)
	}
}

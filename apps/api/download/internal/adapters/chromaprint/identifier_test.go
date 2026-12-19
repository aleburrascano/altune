package chromaprint_test

import (
	"altune/api/download/internal/adapters/chromaprint"
	"altune/api/download/internal/core"
	"altune/api/platform/outbound"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/resilience"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func newIdentifier(t *testing.T, settings chromaprint.Settings) *chromaprint.Identifier {
	t.Helper()
	id, err := chromaprint.NewIdentifier(t.Context(), &http.Client{}, settings)
	if err != nil {
		t.Fatalf("NewIdentifier: %v", err)
	}
	return id
}

type scoredResult struct {
	ID         string            `json:"id"`
	Score      float64           `json:"score"`
	Recordings []linkedRecording `json:"recordings,omitempty"`
}

type linkedRecording struct {
	ID       string  `json:"id"`
	Title    string  `json:"title,omitempty"`
	Duration float64 `json:"duration,omitempty"`
}

func linkedTo(id string, score float64, recording linkedRecording) scoredResult {
	return scoredResult{ID: id, Score: score, Recordings: []linkedRecording{recording}}
}

func acoustIDAnswer(results ...scoredResult) string {
	if results == nil {
		results = []scoredResult{}
	}
	raw, err := json.Marshal(map[string]any{"status": "ok", "results": results})
	if err != nil {
		panic(fmt.Sprintf("encode the AcoustID answer: %v", err))
	}
	return string(raw)
}

func TestNewIdentifier_RefusesANilClient(t *testing.T) {
	id, err := chromaprint.NewIdentifier(t.Context(), nil, chromaprint.Settings{BinDir: t.TempDir(), APIKey: "key"})

	if !errors.Is(err, chromaprint.ErrClientRequired) {
		t.Fatalf("err = %v, want ErrClientRequired", err)
	}
	if id != nil {
		t.Errorf("identifier = %v, want nil beside the error", id)
	}
}

func TestNewIdentifier_SendsLookupsThroughTheClientItWasGiven(t *testing.T) {
	srv := lookupServerServing(acoustIDAnswer())
	defer srv.Close()
	var through int
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		through++
		return outbound.DefaultTransport().RoundTrip(r)
	})}
	id, err := chromaprint.NewIdentifier(t.Context(), client, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: "real-key", Endpoint: srv.URL})
	if err != nil {
		t.Fatalf("NewIdentifier: %v", err)
	}

	if _, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{}); err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if through != 1 {
		t.Errorf("requests through the supplied client = %d, want 1", through)
	}
}

func TestIdentify_MarksTheLookupPostRetrySafeSoTheTransportMayRetryIt(t *testing.T) {
	srv := lookupServerServing(acoustIDAnswer())
	defer srv.Close()
	var marked bool
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		marked = resilience.IsRetrySafe(r.Context())
		return outbound.DefaultTransport().RoundTrip(r)
	})}
	id, err := chromaprint.NewIdentifier(t.Context(), client, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: "real-key", Endpoint: srv.URL})
	if err != nil {
		t.Fatalf("NewIdentifier: %v", err)
	}

	if _, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{}); err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if !marked {
		t.Error("the lookup POST was not marked retry-safe, so the transport would never retry a throttled answer")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func matchFromBody(t *testing.T, body string) core.RecordingMatch {
	t.Helper()
	srv := lookupServerServing(body)
	t.Cleanup(srv.Close)
	match, err := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: "real-key", Endpoint: srv.URL}).Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}
	return match
}

func TestIdentify_PicksHighestScoreAboveThreshold(t *testing.T) {
	got := matchFromBody(t, acoustIDAnswer(
		linkedTo("weak", 0.9, linkedRecording{ID: "mbid-a"}),
		linkedTo("strong", 0.98, linkedRecording{ID: "mbid-b"})))

	if got.FingerprintID != "strong" {
		t.Errorf("AcoustID = %q, want strong", got.FingerprintID)
	}
	if !slices.Contains(got.MBIDs, "mbid-b") {
		t.Errorf("MBIDs = %v, want mbid-b", got.MBIDs)
	}
}

func TestIdentify_IgnoresLowScores(t *testing.T) {
	got := matchFromBody(t, acoustIDAnswer(linkedTo("weak", 0.3, linkedRecording{ID: "mbid-a"})))
	if got.Known() {
		t.Errorf("a below-threshold result must not count as known, got %+v", got)
	}
}

func TestIdentify_KeepsResultsWithOnlyAnAcoustID(t *testing.T) {
	got := matchFromBody(t, acoustIDAnswer(scoredResult{ID: "acoustid-only", Score: 0.99}))
	if !got.Known() {
		t.Fatalf("an AcoustID with no MusicBrainz links still identifies the audio, got %+v", got)
	}
	if got.FingerprintID != "acoustid-only" {
		t.Errorf("AcoustID = %q, want acoustid-only", got.FingerprintID)
	}
}

type recordingTransport struct{ urls []string }

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.urls = append(r.urls, req.URL.String())
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(acoustIDAnswer())),
		Request:    req,
	}, nil
}

func TestNewIdentifier_DefaultsToAcoustIDEndpoint(t *testing.T) {
	transport := &recordingTransport{}
	id, err := chromaprint.NewIdentifier(t.Context(), &http.Client{Transport: transport}, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: "key"})
	if err != nil {
		t.Fatalf("NewIdentifier: %v", err)
	}

	if _, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{}); err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if want := []string{"https://api.acoustid.org/v2/lookup"}; !slices.Equal(transport.urls, want) {
		t.Errorf("requests = %v, want %v", transport.urls, want)
	}
}

func TestNewIdentifier_ABlankKeyLogsOneWarnAndDisablesTheIdentifier(t *testing.T) {
	for name, key := range map[string]string{"empty": "", "spaces": "   ", "other whitespace": "   \t\n "} {
		t.Run(name, func(t *testing.T) { wantBlankKeyRefused(t, key) })
	}
}

func wantBlankKeyRefused(t *testing.T, key string) {
	t.Helper()
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	if !newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 200), APIKey: "key"}).Available() {
		t.Fatal("the identifier with a key is not available, so a blank key would decide nothing")
	}
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 200), APIKey: key})

	if id.Available() {
		t.Error("a blank key must not report the identifier as available")
	}

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("blank key logged %d lines, want exactly 1:\n%s", len(lines), logs.String())
	}
	var record struct {
		Level string `json:"level"`
		Msg   string `json:"msg"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	if record.Level != "WARN" {
		t.Errorf("level = %q, want WARN", record.Level)
	}
	if !strings.HasPrefix(record.Msg, "chromaprint: AcoustID API key is empty or blank") {
		t.Errorf("msg = %q, want the empty-or-blank AcoustID key warning", record.Msg)
	}
}

func TestNewIdentifier_NonBlankKeyLogsNothing(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	newIdentifier(t, chromaprint.Settings{BinDir: t.TempDir(), APIKey: "key"})

	if logs.Len() != 0 {
		t.Errorf("a non-blank key logged:\n%s", logs.String())
	}
}

func TestLookup_EmptyKeyReturnsError(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer srv.Close()
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: "", Endpoint: srv.URL})

	_, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})

	if !errors.Is(err, chromaprint.ErrMissingAPIKey) {
		t.Fatalf("Identify with empty key err = %v, want ErrChromaprintMissingAPIKey", err)
	}
	if hits != 0 {
		t.Errorf("hits = %d, want 0 without a key", hits)
	}
}

const emptyFingerprint = "empty"

var fakeFpcalcDirs = map[string]string{}

func TestMain(m *testing.M) {
	root, err := os.MkdirTemp("", "chromaprint-fpcalc-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "create fake fpcalc root: %v\n", err)
		os.Exit(1)
	}
	code := runWithFakeFpcalcs(m, root)
	_ = os.RemoveAll(root)
	os.Exit(code)
}

func runWithFakeFpcalcs(m *testing.M, root string) int {
	if err := writeFakeFpcalcs(root); err != nil {
		fmt.Fprintf(os.Stderr, "write fake fpcalc: %v\n", err)
		return 1
	}
	return m.Run()
}

func writeFakeFpcalcs(root string) error {
	outputs := map[string]string{emptyFingerprint: `{"duration": 0, "fingerprint": ""}`}
	for _, seconds := range []float64{100, 130, 200, 236} {
		outputs[fmt.Sprintf("%g", seconds)] = fmt.Sprintf(`{"duration": %g, "fingerprint": "AQAAdkmVJUqSpNce"}`, seconds)
	}
	for name, output := range outputs {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			return fmt.Errorf("make the fake fpcalc dir: %w", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "fpcalc"), []byte("#!/bin/sh\nprintf '"+output+"'\n"), 0o755); err != nil {
			return fmt.Errorf("write the fake fpcalc: %w", err)
		}
		fakeFpcalcDirs[name] = dir
	}
	return nil
}

func fakeFpcalcDir(t *testing.T, duration float64) string {
	t.Helper()
	dir, ok := fakeFpcalcDirs[fmt.Sprintf("%g", duration)]
	if !ok {
		t.Fatalf("no fake fpcalc reports %gs; add it to writeFakeFpcalcs", duration)
	}
	return dir
}

func TestIdentify_SendsCandidateDurationNotFpcalcsMeasuredLength(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(acoustIDAnswer()))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 130), APIKey: "real-key", Endpoint: srv.URL})

	if _, err := id.Identify(t.Context(), "/tmp/preview.mp3", music.KnownTrackLength(236)); err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if got := gotForm.Get("duration"); got != "236" {
		t.Errorf("duration = %q, want 236 (the candidate's full length)", got)
	}
	if got := gotForm.Get("meta"); got != "recordings releasegroups" {
		t.Errorf("meta = %q, want %q", got, "recordings releasegroups")
	}
}

func TestIdentify_ReturnsEveryResultAboveTheScoreFloorWithLinkedRecordings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","results":[
			{"id":"ac-weak","score":0.5,"recordings":[{"id":"mb-weak","title":"Below Floor","duration":300}]},
			{"id":"ac-top","score":0.98,"recordings":[{"id":"mb-top","title":"Song One","duration":236,"artists":[{"name":"Artist A"}]}]},
			{"id":"ac-second","score":0.9,"recordings":[{"id":"mb-second","title":"Song Two","duration":220,"artists":[{"name":"Artist B"}]}]}
		]}`))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 236), APIKey: "real-key", Endpoint: srv.URL})

	match, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if match.FingerprintID != "ac-top" || match.Score != 0.98 || !slices.Contains(match.MBIDs, "mb-top") {
		t.Fatalf("top match = %+v, want the ac-top result as before", match)
	}
	if len(match.Results) != 2 {
		t.Fatalf("Results = %+v, want 2 results at or above the score floor", match.Results)
	}
	if match.Results[0].ID != "ac-top" || match.Results[1].ID != "ac-second" {
		t.Errorf("Results order = [%s %s], want [ac-top ac-second]", match.Results[0].ID, match.Results[1].ID)
	}
	got := match.Results[0].Recordings[0]
	want := core.LinkedRecording{MBID: "mb-top", Title: "Song One", Artists: []string{"Artist A"}, Duration: music.KnownTrackLength(236)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("linked recording = %+v, want %+v", got, want)
	}
}

func TestIdentify_CarriesReleaseGroupsOnLinkedRecordings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok","results":[{"id":"ac-top","score":0.98,"recordings":[
			{"id":"mb-live","title":"Song","releasegroups":[
				{"id":"rg-1","title":"Song Live","type":"Album","secondarytypes":["Live","Compilation"]},
				{"id":"rg-2","title":"Song","type":"Single"}]},
			{"id":"mb-bare","title":"Song"}]}]}`))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 236), APIKey: "real-key", Endpoint: srv.URL})
	match, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}

	recs := match.Results[0].Recordings
	want := []core.ReleaseGroup{
		{MBID: "rg-1", Title: "Song Live", Type: "Album", SecondaryTypes: []string{"Live", "Compilation"}},
		{MBID: "rg-2", Title: "Song", Type: "Single"},
	}
	if !reflect.DeepEqual(recs[0].ReleaseGroups, want) {
		t.Errorf("release groups = %+v, want %+v", recs[0].ReleaseGroups, want)
	}
	if recs[1].ReleaseGroups != nil {
		t.Errorf("a recording without release groups must carry nil, got %+v", recs[1].ReleaseGroups)
	}
}

func TestIdentify_TheMatchIsTheTopResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(acoustIDAnswer(
			linkedTo("ac-first", 0.95, linkedRecording{ID: "mb-first"}),
			linkedTo("ac-tied", 0.95, linkedRecording{ID: "mb-tied"}))))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 236), APIKey: "real-key", Endpoint: srv.URL})
	match, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}

	top := match.Results[0]
	if top.ID != "ac-first" || match.FingerprintID != top.ID || match.Score != top.Score ||
		!reflect.DeepEqual(match.MBIDs, []core.MBID{"mb-first"}) {
		t.Errorf("match = %+v, want it derived from Results[0] = %+v", match, top)
	}
}

func TestIdentify_ZeroFullLengthForPreviewKeepsFpcalcsMeasuredDuration(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(acoustIDAnswer()))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 130), APIKey: "real-key", Endpoint: srv.URL})

	if _, err := id.Identify(t.Context(), "/tmp/preview.mp3", music.TrackLength{}); err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if got := gotForm.Get("duration"); got != "130" {
		t.Errorf("duration = %q, want 130 (fpcalc's own measured duration, since no hint was given)", got)
	}
}

func TestIdentify_KeepsResultAtExactlyTheScoreFloor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(acoustIDAnswer(linkedTo("ac-floor", 0.85, linkedRecording{ID: "mb-floor", Title: "At Floor", Duration: 200}))))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 200), APIKey: "real-key", Endpoint: srv.URL})

	match, err := id.Identify(t.Context(), "/tmp/floor.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if len(match.Results) != 1 || match.Results[0].ID != "ac-floor" {
		t.Fatalf("Results = %+v, want the result scored exactly at the floor kept", match.Results)
	}
}

func TestIdentify_TiedScoresKeepStableInputOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(acoustIDAnswer(
			linkedTo("ac-first", 0.9, linkedRecording{ID: "mb-first", Title: "First", Duration: 200}),
			linkedTo("ac-second", 0.9, linkedRecording{ID: "mb-second", Title: "Second", Duration: 210}))))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 200), APIKey: "real-key", Endpoint: srv.URL})

	match, err := id.Identify(t.Context(), "/tmp/tied.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if len(match.Results) != 2 || match.Results[0].ID != "ac-first" || match.Results[1].ID != "ac-second" {
		t.Fatalf("Results = %+v, want tied scores to keep the committed input order [ac-first ac-second]", match.Results)
	}
}

const acoustIDBodyCap = 2 << 20

func lookupServerServing(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
}

func matchingLookupBodyPaddedTo(t *testing.T, size int) string {
	t.Helper()
	valid := acoustIDAnswer(linkedTo("ac-top", 0.98, linkedRecording{ID: "mb-top", Title: "Song One", Duration: 236}))
	if size < len(valid) {
		t.Fatalf("size %d too small for a valid body", size)
	}
	return valid + strings.Repeat(" ", size-len(valid))
}

func TestIdentify_OversizedBodyWhoseCappedPrefixHoldsAMatchIsRejected(t *testing.T) {
	srv := lookupServerServing(matchingLookupBodyPaddedTo(t, acoustIDBodyCap+1024))
	defer srv.Close()
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 236), APIKey: "real-key", Endpoint: srv.URL})

	match, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})

	if err == nil {
		t.Fatalf("an oversized body must error, not yield the prefix's match; got %+v", match)
	}
	if !strings.Contains(err.Error(), "read acoustid response: ") {
		t.Errorf("err = %q, want it to name the read of the acoustid lookup response", err)
	}
	if match.FingerprintID != "" || slices.Contains(match.MBIDs, "mb-top") {
		t.Errorf("match = %+v, want the zero match on error", match)
	}
}

func TestIdentify_BodyExactlyAtTheCapHoldingAMatchIsRejected(t *testing.T) {
	srv := lookupServerServing(matchingLookupBodyPaddedTo(t, acoustIDBodyCap))
	defer srv.Close()
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 236), APIKey: "real-key", Endpoint: srv.URL})

	match, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})

	if err == nil {
		t.Fatalf("a body at the cap must error; got %+v", match)
	}
}

func TestIdentify_BodyJustUnderTheCapStillReturnsItsMatch(t *testing.T) {
	srv := lookupServerServing(matchingLookupBodyPaddedTo(t, acoustIDBodyCap-1))
	defer srv.Close()
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 236), APIKey: "real-key", Endpoint: srv.URL})

	match, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{})
	if err != nil {
		t.Fatalf("a body under the cap must parse, got %v", err)
	}
	if match.FingerprintID != "ac-top" || !slices.Contains(match.MBIDs, "mb-top") {
		t.Errorf("match = %+v, want ac-top linked to mb-top", match)
	}
}

func TestLookup_EndlessStreamingBodyReturnsAnErrorPromptly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(acoustIDAnswer()))
		chunk := []byte(strings.Repeat(" ", 64<<10))
		for {
			if r.Context().Err() != nil {
				return
			}
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: "real-key", Endpoint: srv.URL})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, err := id.Identify(ctx, "/tmp/full.mp3", music.TrackLength{})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("an endless body must error, got nil")
		}
		if ctx.Err() != nil {
			t.Fatalf("returned only because the context expired (%v); the cap must stop the read", err)
		}
	case <-timingtest.After(15 * time.Second):
		t.Fatal("lookup kept reading an endless body")
	}
}

func throttlingServer(t *testing.T, throttled int, okBody string) (*httptest.Server, *int) {
	t.Helper()
	hits := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*hits++
		if *hits <= throttled {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(okBody))
	}))
	t.Cleanup(srv.Close)
	return srv, hits
}

func throttleMatchBody() string {
	return acoustIDAnswer(linkedTo("ac-1", 0.97, linkedRecording{ID: "mb-1"}))
}

func TestIdentify_AThrottledAnswerSurfacesErrIdentifyThrottledWithoutAnAdapterRetry(t *testing.T) {
	srv, hits := throttlingServer(t, 2, throttleMatchBody())
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 130), APIKey: "real-key", Endpoint: srv.URL})

	_, err := id.Identify(t.Context(), "/tmp/a.mp3", music.TrackLength{})

	if !errors.Is(err, core.ErrIdentifyThrottled) {
		t.Fatalf("err = %v, want ErrIdentifyThrottled", err)
	}
	if want := "acoustid lookup: status 429: acoustid: throttled"; err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
	if *hits != 1 {
		t.Errorf("hits = %d, want 1: retrying a throttled call belongs to the transport", *hits)
	}
}

func TestIdentify_NoMatchIsZeroMatchAndServerErrorIsNotThrottled(t *testing.T) {
	srv, _ := throttlingServer(t, 0, acoustIDAnswer())
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 130), APIKey: "real-key", Endpoint: srv.URL})
	match, err := id.Identify(t.Context(), "/tmp/a.mp3", music.TrackLength{})
	if err != nil || match.Known() {
		t.Fatalf("no-match = %+v, %v; want zero match and nil error", match, err)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()
	id = newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 130), APIKey: "real-key", Endpoint: failing.URL})
	_, err = id.Identify(t.Context(), "/tmp/a.mp3", music.TrackLength{})
	if err == nil || errors.Is(err, core.ErrIdentifyThrottled) {
		t.Errorf("500 err = %v, want a non-throttled error", err)
	}
}

func TestLookup_SendsAPIKeyInPostFormNotURL(t *testing.T) {
	const apiKey = "secret-api-key"

	var gotURL, gotMethod string
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		gotMethod = r.Method
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(acoustIDAnswer()))
	}))
	defer srv.Close()

	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDir(t, 100), APIKey: apiKey, Endpoint: srv.URL})
	if _, err := id.Identify(t.Context(), "/tmp/full.mp3", music.TrackLength{}); err != nil {
		t.Fatalf("Identify: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if strings.Contains(gotURL, apiKey) {
		t.Errorf("API key leaked into request URL %q", gotURL)
	}
	if got := gotForm.Get("client"); got != apiKey {
		t.Errorf("form client = %q, want %q", got, apiKey)
	}
}

func TestIdentify_EmptyFingerprintIsAnError(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer srv.Close()
	id := newIdentifier(t, chromaprint.Settings{BinDir: fakeFpcalcDirs[emptyFingerprint], APIKey: "real-key", Endpoint: srv.URL})

	_, err := id.Identify(t.Context(), "/tmp/broken.mp3", music.TrackLength{})

	if !errors.Is(err, core.ErrEmptyFingerprint) {
		t.Fatalf("err = %v, want ErrEmptyFingerprint", err)
	}
	if want := "/tmp/broken.mp3: fpcalc: empty fingerprint"; err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
	if hits != 0 {
		t.Errorf("lookup hits = %d, want 0 when there is no fingerprint", hits)
	}
}

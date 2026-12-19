package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

type offeringSource struct {
	found    []core.AudioCandidate
	fetchErr error

	mu      sync.Mutex
	fetched []string
}

func (s *offeringSource) Name() core.SourceName { return "offering" }

func (s *offeringSource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return s.found, nil
}

func (s *offeringSource) Fetch(_ context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	s.mu.Lock()
	s.fetched = append(s.fetched, candidate.URL)
	s.mu.Unlock()
	if s.fetchErr != nil {
		return core.FetchedAudio{}, s.fetchErr
	}
	path := filepath.Join(outDir, "audio.mp3")
	return core.FetchedAudio{Path: path}, writeFixture(path, []byte("audio bytes"))
}

func (s *offeringSource) fetches() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.fetched)
}

func (s *offeringSource) tried(url string) bool {
	return slices.Contains(s.fetches(), url)
}

func readyTrackRejecting(t *testing.T, sourceURL string, rejected ...core.SourceKey) servedTrack {
	t.Helper()
	served := seedReadyTrack(t)
	track, _ := served.ledger.Track(served.trackID)
	track.AudioSourceURL = &sourceURL
	track.RejectedSourceKeys = rejected
	served.ledger.Seed(track)
	return served
}

func pendingSongBy(artist, title string) memory.LedgerTrack {
	song := pendingSong()
	song.Artist, song.Title = artist, title
	return song
}

type lengthProber float64

func (p lengthProber) ProbeDuration(context.Context, string) (music.TrackLength, error) {
	return music.KnownTrackLength(float64(p)), nil
}

func (lengthProber) ValidateDecodable(context.Context, string) error { return nil }

func TestExecuteReplace_SeedsExclusionsFromMemoryAndTheCurrentSource(t *testing.T) {
	track := readyTrackRejecting(t, "https://music.youtube.com/watch?v=currentAAAA", "youtube:previousAAA")
	source := &offeringSource{fetchErr: errors.New("fetch disabled in this test"), found: downloadtest.BlindingLightsAt(
		"https://www.youtube.com/watch?v=currentAAAA",
		"https://www.youtube.com/watch?v=previousAAA",
		"https://www.youtube.com/watch?v=freshAAAAAA",
	)}
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: track.ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: track.store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: noStages()})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID})

	if !source.tried("https://www.youtube.com/watch?v=freshAAAAAA") {
		t.Fatalf("the replace never reached an unexcluded candidate; tried %v", source.fetches())
	}
	if source.tried("https://www.youtube.com/watch?v=currentAAAA") {
		t.Error("the currently stored source must be excluded under any URL spelling")
	}
	if source.tried("https://www.youtube.com/watch?v=previousAAA") {
		t.Error("a source rejected by an earlier replace must stay excluded — otherwise re-acquire toggles")
	}
}

func TestExecuteReplace_RemembersTheReplacedSourceBesideTheEarlierRejectedOnes(t *testing.T) {
	track := readyTrackRejecting(t, "https://www.youtube.com/watch?v=currentAAAA", "youtube:previousAAA")

	if err := track.service().ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	updated, _ := track.ledger.Track(track.trackID)
	if want := []core.SourceKey{"youtube:previousAAA", "youtube:currentAAAA"}; !slices.Equal(updated.RejectedSourceKeys, want) {
		t.Fatalf("rejected keys = %v, want %v: the earlier rejection kept and the replaced source added", updated.RejectedSourceKeys, want)
	}
	if updated.AudioSourceURL == nil || *updated.AudioSourceURL != "https://www.youtube.com/watch?v=freshAAAAAA" {
		t.Errorf("audio source = %v, want the newly stored candidate", updated.AudioSourceURL)
	}
}

func cuttingCrewRunOffered(t *testing.T, candidate core.AudioCandidate) *pipeline.AcquisitionContext {
	t.Helper()
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "I've Been in Love Before", Artist: "Cutting Crew", CatalogDuration: music.KnownTrackLength(253)}}
	source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{candidate}}
	_ = runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)
	return ac
}

func TestExecute_PersistsRejectionSummaryInFailureReason(t *testing.T) {
	song := pendingSongBy("Cutting Crew", "I've Been in Love Before")
	ledger := memory.NewLedger(song)
	source := &downloadtest.AnsweringSource{Source: "ytdlp", Found: []core.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=cookingAAAA",
		downloadtest.WithTitle("Completely Unrelated Cooking Show Full Episode Forty Seven Nonsense"),
		downloadtest.WithChannel("CookingChannel"),
	)}}

	_ = acquireService(ledger, pipeline.NewSourceRegistry(source), &objectStore{objects: map[core.AudioRef]string{}}).
		Execute(t.Context(), core.AcquisitionJob{UserID: song.UserId, TrackID: song.ID})

	if code := persistedCode(t, ledger, song.ID); code != music.FailureNoMatchFound {
		t.Fatalf("failure code = %q, want %q", code, music.FailureNoMatchFound)
	}
	if got, _ := ledger.Track(song.ID); !strings.Contains(got.FailureReason, "1 identity") {
		t.Errorf("failure reason should carry the per-candidate breakdown, got %q", got.FailureReason)
	}
}

func TestExecute_AttemptCapReportsUntriedCandidatesApart(t *testing.T) {
	const attemptCap, untried = 8, 3
	song := pendingSongBy("Cutting Crew", "I've Been in Love Before")
	ledger := memory.NewLedger(song)
	source := &offeringSource{fetchErr: errors.New("boom")}
	for i := range attemptCap + untried {
		source.found = append(source.found, downloadtest.Candidate(
			fmt.Sprintf("https://www.youtube.com/watch?v=cuttingcr%02d", i),
			downloadtest.WithTitle("Cutting Crew - I've Been in Love Before"),
			downloadtest.WithChannel("Cutting Crew"),
		))
	}

	_ = acquireService(ledger, pipeline.NewSourceRegistry(source), &objectStore{objects: map[core.AudioRef]string{}}).
		Execute(t.Context(), core.AcquisitionJob{UserID: song.UserId, TrackID: song.ID})

	if got := len(source.fetches()); got != attemptCap {
		t.Fatalf("download attempts = %d, want the cap %d", got, attemptCap)
	}
	want := fmt.Sprintf("all %d candidates rejected (%d download), %d not tried", attemptCap, attemptCap, untried)
	if got, _ := ledger.Track(song.ID); !strings.Contains(got.FailureReason, want) {
		t.Errorf("failure reason = %q, want it to contain %q", got.FailureReason, want)
	}
}

func TestExecute_AnUnmeasuredLengthSkipCountsInTheSummaryButOnlyTheProbedRejectionIsRemembered(t *testing.T) {
	const mbid = "11111111-2222-3333-4444-555555555555"
	song := pendingSongBy("The Weeknd", "Blinding Lights")
	song.CatalogDuration = music.KnownTrackLength(200)
	ledger := memory.NewLedger(song)
	offered := downloadtest.BlindingLightsAt("https://www.youtube.com/watch?v=shortshort1", "https://www.youtube.com/watch?v=probedAAAAA")
	offered[0].Duration = music.KnownTrackLength(30)
	short, probed := offered[0].URL, offered[1].URL
	source := &offeringSource{found: offered}
	remembered := memory.NewRejectionRepo(clock.Now, song.ID)
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: &objectStore{objects: map[core.AudioRef]string{}}, Workspace: scratchfiles.New(), Verification: resolving(resolvedTo(mbid), downloadtest.VerificationPorts()), Stages: noStages(rejectingInto(remembered), probedBy(lengthProber(30)))})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: song.UserId, TrackID: song.ID})

	if source.tried(short) {
		t.Fatalf("download attempts = %v, the search-length candidate must never be downloaded", source.fetches())
	}
	if got, _ := ledger.Track(song.ID); !strings.Contains(got.FailureReason, "all 2 candidates rejected (2 duration)") {
		t.Errorf("failure reason = %q, want both the unmeasured skip and the probed rejection counted", got.FailureReason)
	}
	recorded := remembered.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("remembered = %+v, want only the probed rejection of %q", recorded, probed)
	}
	got := recorded[0]
	basis := core.RejectionBasis{ExpectedSeconds: 200, ReferenceMBID: mbid}
	if got.TrackID != song.ID || got.SourceKey != sourcekey.Of(probed) || got.Reason != string(pipeline.RejectDuration) || got.Basis != basis {
		t.Errorf("remembered %+v, want track %s, source %q, reason %q and basis %+v",
			got, song.ID, sourcekey.Of(probed), pipeline.RejectDuration, basis)
	}
}

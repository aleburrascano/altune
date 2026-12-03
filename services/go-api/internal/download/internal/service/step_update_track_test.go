package service_test

import (
	"altune/go-api/internal/download/downloadtest"
	"altune/go-api/internal/download/internal/adapters/evidence"
	"altune/go-api/internal/download/internal/adapters/memory"
	"altune/go-api/internal/download/internal/adapters/scratchfiles"
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/service"
	"altune/go-api/internal/shared/events"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/music"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestExecute_MarksTheTrackReadyOnTheFileItStored(t *testing.T) {
	track := pendingBlindingLights()
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: track})
	store := &objectStore{objects: map[string]string{}}
	svc := mustAcquisitionServices(ledger, service.NewSourceRegistry(freshAudioSource{}), store,
		scratchfiles.New(), noVerification(), noStages())

	err := svc.Execute(context.Background(), domain.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	requireReady(t, ledger, track.ID, err)
	want := service.BuildAudioRef(service.TrackRef{
		ID: track.ID.String(), UserID: domain.UserID(track.UserId.String()), Title: track.Title, Artist: track.Artist, Album: track.Album,
	}, "audio.mp3")
	if got, _ := ledger.Track(track.ID); got.AudioRef == nil || *got.AudioRef != want {
		t.Fatalf("audio ref = %v, want %q", got.AudioRef, want)
	}
	if !store.holds(want) {
		t.Errorf("the store does not hold %q, the file the track now points at", want)
	}
}

func TestExecuteReplace_SwapsTheServingFileForTheOneItStored(t *testing.T) {
	served := seedReadyTrack(t)

	if err := served.service().ExecuteReplace(context.Background(), domain.AcquisitionJob{UserID: served.userID, TrackID: served.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	got, _ := served.ledger.Track(served.trackID)
	if got.Status != domain.TrackReady || got.AudioRef == nil || *got.AudioRef == served.originalRef {
		t.Fatalf("track = %v on %v, want ready on a new file, not the original %q", got.Status, got.AudioRef, served.originalRef)
	}
	if !served.store.holds(*got.AudioRef) {
		t.Errorf("the store does not hold %q, the file the track now serves", *got.AudioRef)
	}
}

type vanishingLedger struct{ *memory.Ledger }

func (vanishingLedger) Complete(context.Context, ids.TrackId, ids.UserId, domain.ClaimNumber, domain.Completion) error {
	return domain.ErrTrackNotFound
}

func TestExecute_ATrackGoneAtTheCommitFailsTheRunAsAcquisitionFailed(t *testing.T) {
	track := pendingBlindingLights()
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: track})
	svc := mustAcquisitionServices(vanishingLedger{ledger}, service.NewSourceRegistry(freshAudioSource{}),
		&objectStore{objects: map[string]string{}}, scratchfiles.New(), noVerification(), noStages())

	err := svc.Execute(context.Background(), domain.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if err == nil || !strings.Contains(err.Error(), "track not found for update") {
		t.Fatalf("Execute = %v, want the update step's track-not-found failure", err)
	}
	if code := persistedCode(t, ledger, track.ID); code != music.FailureAcquisitionFailed {
		t.Errorf("persisted failure code = %q, want %q: failure_reason is stored and shown to the client", code, music.FailureAcquisitionFailed)
	}
}

type progressRecorder struct {
	mu     sync.Mutex
	stages []string
}

func (p *progressRecorder) Publish(_ context.Context, _ ids.UserId, payload events.Payload) {
	progress, ok := payload.(events.TrackAcquisitionProgress)
	if !ok {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stages = append(p.stages, string(progress.Stage))
}

func (p *progressRecorder) published() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.stages)
}

func TestScheduledRun_TellsTheClientWhenItReachesTheUpdateTrackStage(t *testing.T) {
	track := memory.LedgerTrack{TrackSnapshot: pendingBlindingLights()}
	ledger := memory.NewLedger(track)
	svc := mustAcquisitionServices(ledger, service.NewSourceRegistry(freshAudioSource{}),
		&objectStore{objects: map[string]string{}}, scratchfiles.New(), noVerification(), noStages())
	progress := &progressRecorder{}

	outcome := scheduleOnce(t, svc, track, nil, withTestSchedulerEvents(progress))

	if !outcome.settled {
		t.Fatalf("job outcome = %+v, want the run settled", outcome)
	}
	if stages := progress.published(); !slices.Contains(stages, "update_track") {
		t.Errorf("progress stages = %v, want %q among them: the mobile client renders this name", stages, "update_track")
	}
}

func TestReplaceGated_AnUnprobedFileGetsNoLengthRescue(t *testing.T) {
	const recording = "mb-blinding"
	served := seedReadyTrack(t)
	source := &offeringSource{found: []domain.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=fanUploadAA",
		downloadtest.WithTitle("The Weeknd - Blinding Lights"),
		downloadtest.WithChannel("Some Fan"),
		downloadtest.WithKind(domain.KindUpload),
		downloadtest.WithDuration(285),
		downloadtest.WithCategories([]string{"Music"}),
	)}}
	svc := mustAcquisitionServices(served.ledger, service.NewSourceRegistry(source), served.store,
		scratchfiles.New(), resolving(&resolver{identity: domain.ResolvedRecording{MBID: recording, MBIDs: []domain.MBID{recording}}},
			verifiedBy(&identifier{match: domain.RecordingMatch{AcoustID: "ac-1", Results: []domain.AcoustIDResult{
				{Score: 0.97, Recordings: []domain.LinkedRecording{{MBID: recording}}},
			}}})), noStages(deletingFrom(served.store)))
	snapshot, err := served.ledger.Get(context.Background(), served.trackID, served.userID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	gate := service.ReplacementGate{Current: domain.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}

	_, err = svc.ReplaceGated(context.Background(), domain.AcquisitionJob{UserID: served.userID}, snapshot, gate)

	if !errors.Is(err, service.ErrNotAnUpgrade) {
		t.Fatalf("ReplaceGated = %v, want ErrNotAnUpgrade: the source's claimed 285 s was never measured", err)
	}
	if !source.tried("https://www.youtube.com/watch?v=fanUploadAA") {
		t.Fatalf("the fan upload was never fetched, so the gate never judged it; tried %v", source.fetches())
	}
	if got, _ := served.ledger.Track(served.trackID); got.AudioRef == nil || *got.AudioRef != served.originalRef {
		t.Errorf("audio ref = %v, want the original %q kept", got.AudioRef, served.originalRef)
	}
}

const (
	blindingLightsRecording = "mb-blinding-lights"
	blindingLightsLength    = 200.0
)

func hardFingerprintOn(mbid string) *identifier {
	return &identifier{match: domain.RecordingMatch{AcoustID: "ac-1", Results: []domain.AcoustIDResult{
		{Score: 0.97, Recordings: []domain.LinkedRecording{{MBID: domain.MBID(mbid)}}},
	}}}
}

type storedAcquisition struct {
	track    memory.LedgerTrack
	evidence domain.AcquisitionEvidence
	keys     map[string]json.RawMessage
}

func acquireStoring(t *testing.T, candidate domain.AudioCandidate, opts ...func(*service.AcquireTrackAudioService)) storedAcquisition {
	t.Helper()
	return acquireStoringVerified(t, candidate, noVerification(), opts...)
}

func acquireStoringVerified(t *testing.T, candidate domain.AudioCandidate, wiring service.VerificationPorts, opts ...func(*service.AcquireTrackAudioService)) storedAcquisition {
	t.Helper()
	track := pendingBlindingLights()
	track.CatalogDuration = music.KnownTrackLength(blindingLightsLength)
	ledger, err := acquireVerified(t, track, &offeringSource{found: []domain.AudioCandidate{candidate}}, wiring, noStages(), opts...)
	requireReady(t, ledger, track.ID, err)
	got, _ := ledger.Track(track.ID)
	stored := storedAcquisition{track: got}
	decoded, err := evidence.NewCodec().Decode(got.Evidence)
	if err != nil {
		t.Fatalf("evidence not stored as JSON: %v (%q)", err, got.Evidence)
	}
	stored.evidence = decoded
	if err := json.Unmarshal(got.Evidence, &stored.keys); err != nil {
		t.Fatalf("evidence not a JSON object: %v (%q)", err, got.Evidence)
	}
	return stored
}

func blindingLightsBy(channel string, kind domain.CandidateKind) domain.AudioCandidate {
	return downloadtest.Candidate(
		"https://www.youtube.com/watch?v=blindingAAA",
		downloadtest.WithTitle("The Weeknd - Blinding Lights"),
		downloadtest.WithChannel(channel),
		downloadtest.WithKind(kind),
		downloadtest.WithCategories([]string{"Music"}),
	)
}

func TestExecute_StoresTheVerdictScoreSourceTitleAndTheirConfidence(t *testing.T) {
	candidate := blindingLightsBy("The Weeknd - Topic", domain.KindUpload)
	candidate.Title = "The Weeknd - Blinding Lights (Official Audio)"

	stored := acquireStoringVerified(t, candidate,
		resolving(resolvedTo(blindingLightsRecording), verifiedBy(hardFingerprintOn(blindingLightsRecording))))

	if e := stored.evidence; e.Verdict != "hard" || e.AcoustIDScore != 0.97 || e.SourceTitle != candidate.Title {
		t.Errorf("evidence = %+v, want verdict hard, acoustid_score 0.97 and the source title %q", e, candidate.Title)
	}
	if want := service.ScoreConfidence(stored.evidence, blindingLightsLength); stored.track.Confidence != want {
		t.Errorf("stored confidence = %v, want %v, the score of the stored evidence", stored.track.Confidence, want)
	}
}

func TestExecute_StoresTheSourceKindGenerationAndGradePerKind(t *testing.T) {
	cases := []struct {
		name       string
		channel    string
		kind       domain.CandidateKind
		omv        bool
		identifier *identifier
		wantKind   domain.SourceKind
		wantGrade  domain.Grade
	}{
		{"art track proven by fingerprint", "The Weeknd - Topic", domain.KindArtTrack, false, hardFingerprintOn(blindingLightsRecording), domain.ArtTrack, domain.GradeA},
		{"official video proven by fingerprint", "The Weeknd", domain.KindPinnedVideo, true, hardFingerprintOn(blindingLightsRecording), domain.OfficialVideo, domain.GradeA},
		{"pinned video never seen as official, proven by fingerprint", "The Weeknd", domain.KindPinnedVideo, false, hardFingerprintOn(blindingLightsRecording), domain.FanUpload, domain.GradeB},
		{"artist's own upload proven by fingerprint", "The Weeknd", domain.KindUpload, false, hardFingerprintOn(blindingLightsRecording), domain.LabelUpload, domain.GradeA},
		{"fan upload proven by fingerprint", "Some Fan", domain.KindUpload, false, hardFingerprintOn(blindingLightsRecording), domain.FanUpload, domain.GradeB},
		{"fan upload with no fingerprint answer", "Some Fan", domain.KindUpload, false, nil, domain.FanUpload, domain.GradeD},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := blindingLightsBy(tc.channel, tc.kind)
			candidate.ObservedOMV = tc.omv
			wiring := noVerification()
			if tc.identifier != nil {
				wiring = verifiedBy(tc.identifier)
			}

			e := acquireStoringVerified(t, candidate, resolving(resolvedTo(blindingLightsRecording), wiring)).evidence

			if e.SourceKind != tc.wantKind || e.Grade != tc.wantGrade || e.PipelineGeneration != domain.PipelineGeneration {
				t.Errorf("source_kind=%q grade=%q generation=%d, want %q %q %d", e.SourceKind, e.Grade, e.PipelineGeneration, tc.wantKind, tc.wantGrade, domain.PipelineGeneration)
			}
		})
	}
}

func TestExecute_ADoubtedReferenceNeverGradesA(t *testing.T) {
	identity := domain.ResolvedRecording{MBID: blindingLightsRecording, MBIDs: []domain.MBID{blindingLightsRecording}, ReferenceDoubted: true}

	e := acquireStoringVerified(t, blindingLightsBy("The Weeknd - Topic", domain.KindArtTrack),
		resolving(&resolver{identity: identity}, verifiedBy(hardFingerprintOn(blindingLightsRecording)))).evidence

	if e.Grade != domain.GradeB {
		t.Errorf("grade = %q, want B: a fingerprint on a doubted reference never proves the recording", e.Grade)
	}
}

func TestExecute_AnUncomparedLengthIsStoredAsNullInTheEvidence(t *testing.T) {
	stored := acquireStoring(t, blindingLightsBy("The Weeknd - Topic", domain.KindUpload))

	if v, present := stored.keys["duration_delta_seconds"]; !present || string(v) != "null" {
		t.Errorf("duration_delta_seconds = %s (present %v), want null: no prober measured the file", v, present)
	}
}

func TestExecute_StoredEvidenceHasNoUnsetISRCHit(t *testing.T) {
	stored := acquireStoring(t, blindingLightsBy("The Weeknd - Topic", domain.KindUpload))

	if _, present := stored.keys["isrc_set_hit"]; present {
		t.Errorf("stored evidence carries isrc_set_hit: %s", stored.track.Evidence)
	}
}

type perURLSource struct {
	found   []domain.AudioCandidate
	formats map[string]domain.SourceFormat
	broken  map[string]bool
}

func (perURLSource) Name() domain.SourceName { return "per-url" }

func (s perURLSource) Find(context.Context, domain.FindRequest) ([]domain.AudioCandidate, error) {
	return s.found, nil
}

func (s perURLSource) Fetch(_ context.Context, candidate domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	if s.broken[candidate.URL] {
		return domain.FetchedAudio{}, errors.New("fetch failed")
	}
	path := filepath.Join(outDir, "audio.mp3")
	return domain.FetchedAudio{Path: path, Format: s.formats[candidate.URL]}, os.WriteFile(path, []byte("audio bytes"), 0o600)
}

func TestExecute_StoresTheSourceURLOfTheFileItKept(t *testing.T) {
	const first, second = "https://www.youtube.com/watch?v=firstAAAAAA", "https://www.youtube.com/watch?v=secondAAAAA"
	muxed := domain.SourceFormat{ID: domain.MuxedFallbackFormatID}
	fingerprinted := verifiedBy(hardFingerprintOn(blindingLightsRecording))
	cases := []struct {
		name       string
		firstTitle string
		formats    map[string]domain.SourceFormat
		broken     map[string]bool
		wiring     service.VerificationPorts
		stages     []stageMod
		want       string
	}{
		{
			"a tagged, fingerprint-proven file beside one that failed to fetch", "", nil,
			map[string]bool{first: true},
			fingerprinted,
			[]stageMod{taggedBy(&recordingTagger{})},
			second,
		},
		{"an unproven file beside one that failed to fetch", "", nil, map[string]bool{first: true}, noVerification(), nil, second},
		{
			"a fingerprinted other version on length, held as best effort when nothing better came", "The Weeknd - Blinding Lights (Radio Edit)", nil,
			map[string]bool{second: true},
			fingerprinted,
			[]stageMod{probedBy(lengthProber(blindingLightsLength))},
			first,
		},
		{
			"a muxed file when nothing better came", "",
			map[string]domain.SourceFormat{first: muxed},
			map[string]bool{second: true},
			fingerprinted,
			nil,
			first,
		},
		{
			"an audio-only file chosen over a muxed one", "",
			map[string]domain.SourceFormat{first: muxed},
			nil,
			fingerprinted,
			nil,
			second,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			found := []domain.AudioCandidate{blindingLightsBy("The Weeknd - Topic", domain.KindArtTrack), blindingLightsBy("The Weeknd - Topic", domain.KindArtTrack)}
			found[0].URL, found[1].URL = first, second
			if tc.firstTitle != "" {
				found[0].Title = tc.firstTitle
			}
			track := pendingBlindingLights()
			track.CatalogDuration = music.KnownTrackLength(blindingLightsLength)

			ledger, err := acquireVerified(t, track, perURLSource{found: found, formats: tc.formats, broken: tc.broken}, resolving(resolvedTo(blindingLightsRecording), tc.wiring), noStages(tc.stages...))

			requireReady(t, ledger, track.ID, err)
			if got, _ := ledger.Track(track.ID); got.AudioSourceURL == nil || *got.AudioSourceURL != tc.want {
				t.Errorf("stored source URL = %v, want %q, the file the run kept", got.AudioSourceURL, tc.want)
			}
		})
	}
}

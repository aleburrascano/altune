package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestExecute_MarksTheTrackReadyOnTheFileItStored(t *testing.T) {
	track := pendingBlindingLights()
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: track})
	store := &objectStore{objects: map[core.AudioRef]string{}}
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: noStages()})

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
	want := pipeline.BuildAudioRef(pipeline.TrackRef{
		ID: track.ID, UserID: track.UserId, Title: track.Title, Artist: track.Artist, Album: track.Album,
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

	if err := served.service().ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: served.userID, TrackID: served.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	got, _ := served.ledger.Track(served.trackID)
	if got.Status != core.TrackReady || got.AudioRef == nil || *got.AudioRef == served.originalRef {
		t.Fatalf("track = %v on %v, want ready on a new file, not the original %q", got.Status, got.AudioRef, served.originalRef)
	}
	if !served.store.holds(*got.AudioRef) {
		t.Errorf("the store does not hold %q, the file the track now serves", *got.AudioRef)
	}
}

const (
	blindingLightsRecording = "mb-blinding-lights"
	blindingLightsLength    = 200.0
)

func hardFingerprintOn(mbid string) *identifier {
	return &identifier{match: core.RecordingMatch{FingerprintID: "ac-1", Results: []core.FingerprintHit{
		{Score: 0.97, Recordings: []core.LinkedRecording{{MBID: core.MBID(mbid)}}},
	}}}
}

type storedAcquisition struct {
	track    memory.LedgerTrack
	evidence core.AcquisitionEvidence
	keys     map[string]json.RawMessage
}

func acquireStoring(t *testing.T, candidate core.AudioCandidate) storedAcquisition {
	t.Helper()
	return acquireStoringVerified(t, candidate, downloadtest.VerificationPorts())
}

func acquireStoringVerified(t *testing.T, candidate core.AudioCandidate, wiring pipeline.VerificationPorts) storedAcquisition {
	t.Helper()
	track := pendingBlindingLights()
	track.CatalogDuration = music.KnownTrackLength(blindingLightsLength)
	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(&offeringSource{found: []core.AudioCandidate{candidate}}), Verification: wiring, Stages: noStages()})
	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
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

func blindingLightsBy(channel string, kind core.CandidateKind) core.AudioCandidate {
	return downloadtest.Candidate(
		"https://www.youtube.com/watch?v=blindingAAA",
		downloadtest.WithTitle("The Weeknd - Blinding Lights"),
		downloadtest.WithChannel(channel),
		downloadtest.WithKind(kind),
		downloadtest.WithCategories([]string{"Music"}),
	)
}

func TestExecute_StoresTheVerdictScoreSourceTitleAndTheirConfidence(t *testing.T) {
	candidate := blindingLightsBy("The Weeknd - Topic", core.KindUpload)
	candidate.Title = "The Weeknd - Blinding Lights (Official Audio)"

	stored := acquireStoringVerified(t, candidate,
		resolving(resolvedTo(blindingLightsRecording), verifiedBy(hardFingerprintOn(blindingLightsRecording))))

	if e := stored.evidence; e.Verdict != "hard" || e.FingerprintScore != 0.97 || e.SourceTitle != candidate.Title {
		t.Errorf("evidence = %+v, want verdict hard, acoustid_score 0.97 and the source title %q", e, candidate.Title)
	}
	if want := matching.ScoreConfidence(stored.evidence, blindingLightsLength); stored.track.Confidence != want {
		t.Errorf("stored confidence = %v, want %v, the score of the stored evidence", stored.track.Confidence, want)
	}
}

func TestExecute_TheConfidenceLogKeepsItsEvidenceKeys(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelInfo)

	acquireStoringVerified(t, blindingLightsBy("The Weeknd - Topic", core.KindUpload),
		resolving(resolvedTo(blindingLightsRecording), verifiedBy(hardFingerprintOn(blindingLightsRecording))))

	var logged struct {
		Msg      string                     `json:"msg"`
		Evidence map[string]json.RawMessage `json:"evidence"`
	}
	for line := range strings.Lines(logs.String()) {
		if !strings.Contains(line, `"acquisition.confidence"`) {
			continue
		}
		if err := json.Unmarshal([]byte(line), &logged); err != nil {
			t.Fatalf("read the log line: %v", err)
		}
	}
	want := []string{
		"AcoustIDScore", "Channel", "CompletedAt", "DurationDeltaSeconds", "Grade", "ISRCSource", "PipelineGeneration",
		"Qualifiers", "Resolved", "SourceFormatID", "SourceKbps", "SourceKind", "SourceTitle", "Verdict",
	}
	if got := slices.Sorted(maps.Keys(logged.Evidence)); !slices.Equal(got, want) {
		t.Errorf("evidence keys = %v, want %v: log searches read them", got, want)
	}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[core.AcquisitionEvidence]()) {
		key := field.Name
		if key == "FingerprintScore" {
			key = "AcoustIDScore"
		}
		if _, isLogged := logged.Evidence[key]; !isLogged {
			t.Errorf("the log lacks the evidence field %s: add it to loggedEvidence", field.Name)
		}
	}
	if string(logged.Evidence["AcoustIDScore"]) != "0.97" || string(logged.Evidence["Channel"]) != `"topic"` {
		t.Errorf("evidence = %s, want the score 0.97 and the channel topic", logged.Evidence)
	}
}

func TestExecute_StoresTheSourceKindGenerationAndGradePerKind(t *testing.T) {
	cases := []struct {
		name       string
		channel    string
		kind       core.CandidateKind
		omv        bool
		identifier *identifier
		wantKind   core.SourceKind
		wantGrade  core.Grade
	}{
		{"art track proven by fingerprint", "The Weeknd - Topic", core.KindOfficialAudio, false, hardFingerprintOn(blindingLightsRecording), core.OfficialAudio, core.GradeA},
		{"official video proven by fingerprint", "The Weeknd", core.KindPinnedVideo, true, hardFingerprintOn(blindingLightsRecording), core.OfficialVideo, core.GradeA},
		{"pinned video never seen as official, proven by fingerprint", "The Weeknd", core.KindPinnedVideo, false, hardFingerprintOn(blindingLightsRecording), core.FanUpload, core.GradeB},
		{"artist's own upload proven by fingerprint", "The Weeknd", core.KindUpload, false, hardFingerprintOn(blindingLightsRecording), core.LabelUpload, core.GradeA},
		{"fan upload proven by fingerprint", "Some Fan", core.KindUpload, false, hardFingerprintOn(blindingLightsRecording), core.FanUpload, core.GradeB},
		{"fan upload with no fingerprint answer", "Some Fan", core.KindUpload, false, nil, core.FanUpload, core.GradeD},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := blindingLightsBy(tc.channel, tc.kind)
			candidate.ObservedOfficialVideo = tc.omv
			wiring := downloadtest.VerificationPorts()
			if tc.identifier != nil {
				wiring = verifiedBy(tc.identifier)
			}

			e := acquireStoringVerified(t, candidate, resolving(resolvedTo(blindingLightsRecording), wiring)).evidence

			if e.SourceKind != tc.wantKind || e.Grade != tc.wantGrade || e.PipelineGeneration != core.PipelineGeneration {
				t.Errorf("source_kind=%q grade=%q generation=%d, want %q %q %d", e.SourceKind, e.Grade, e.PipelineGeneration, tc.wantKind, tc.wantGrade, core.PipelineGeneration)
			}
		})
	}
}

func TestExecute_ADoubtedReferenceNeverGradesA(t *testing.T) {
	identity := core.ResolvedRecording{MBID: blindingLightsRecording, MBIDs: []core.MBID{blindingLightsRecording}, ReferenceDoubted: true}

	e := acquireStoringVerified(t, blindingLightsBy("The Weeknd - Topic", core.KindOfficialAudio),
		resolving(&resolver{identity: identity}, verifiedBy(hardFingerprintOn(blindingLightsRecording)))).evidence

	if e.Grade != core.GradeB {
		t.Errorf("grade = %q, want B: a fingerprint on a doubted reference never proves the recording", e.Grade)
	}
}

func TestExecute_AnUncomparedLengthIsStoredAsNullInTheEvidence(t *testing.T) {
	stored := acquireStoring(t, blindingLightsBy("The Weeknd - Topic", core.KindUpload))

	if v, present := stored.keys["duration_delta_seconds"]; !present || string(v) != "null" {
		t.Errorf("duration_delta_seconds = %s (present %v), want null: no prober measured the file", v, present)
	}
}

func TestExecute_StoredEvidenceHasNoUnsetISRCHit(t *testing.T) {
	stored := acquireStoring(t, blindingLightsBy("The Weeknd - Topic", core.KindUpload))

	if _, present := stored.keys["isrc_set_hit"]; present {
		t.Errorf("stored evidence carries isrc_set_hit: %s", stored.track.Evidence)
	}
}

func TestExecute_StoresTheSourceURLOfTheFileItKept(t *testing.T) {
	const first, second = "https://www.youtube.com/watch?v=firstAAAAAA", "https://www.youtube.com/watch?v=secondAAAAA"
	muxed := core.SourceFormat{ID: core.MuxedFallbackFormatID}
	fingerprinted := verifiedBy(hardFingerprintOn(blindingLightsRecording))
	cases := []struct {
		name       string
		firstTitle string
		formats    map[string]core.SourceFormat
		broken     map[string]bool
		wiring     pipeline.VerificationPorts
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
		{"an unproven file beside one that failed to fetch", "", nil, map[string]bool{first: true}, downloadtest.VerificationPorts(), nil, second},
		{
			"a fingerprinted other version on length, held as best effort when nothing better came", "The Weeknd - Blinding Lights (Radio Edit)", nil,
			map[string]bool{second: true},
			fingerprinted,
			[]stageMod{probedBy(lengthProber(blindingLightsLength))},
			first,
		},
		{
			"a muxed file when nothing better came", "",
			map[string]core.SourceFormat{first: muxed},
			map[string]bool{second: true},
			fingerprinted,
			nil,
			first,
		},
		{
			"an audio-only file chosen over a muxed one", "",
			map[string]core.SourceFormat{first: muxed},
			nil,
			fingerprinted,
			nil,
			second,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			found := []core.AudioCandidate{blindingLightsBy("The Weeknd - Topic", core.KindOfficialAudio), blindingLightsBy("The Weeknd - Topic", core.KindOfficialAudio)}
			for i, url := range []string{first, second} {
				found[i].URL, found[i].SourceKey = url, sourcekey.Of(url)
			}
			if tc.firstTitle != "" {
				found[0].Title = tc.firstTitle
			}
			track := pendingBlindingLights()
			track.CatalogDuration = music.KnownTrackLength(blindingLightsLength)

			ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.PerURLSource{Found: found, Formats: tc.formats, Broken: tc.broken}), Verification: resolving(resolvedTo(blindingLightsRecording), tc.wiring), Stages: noStages(tc.stages...)})

			requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
			if got, _ := ledger.Track(track.ID); got.AudioSourceURL == nil || *got.AudioSourceURL != tc.want {
				t.Errorf("stored source URL = %v, want %q, the file the run kept", got.AudioSourceURL, tc.want)
			}
		})
	}
}

type deletedTrackLedger struct{ *memory.Ledger }

func (deletedTrackLedger) Complete(context.Context, core.TrackClaim, core.Completion) error {
	return core.ErrTrackNotFound
}

func (deletedTrackLedger) Fail(context.Context, core.TrackClaim, string) error {
	return core.ErrTrackNotFound
}

func TestExecute_ATrackDeletedAtTheCommitEndsTheRunAsALostLeaseWithNoErrorAndNoFailureEvent(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelInfo)
	track, published := pendingBlindingLights(), &publisher{}
	store := &objectStore{objects: map[core.AudioRef]string{}}
	stages := noStages()
	stages.Events = published
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: deletedTrackLedger{memory.NewLedger(memory.LedgerTrack{TrackSnapshot: track})}, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: stages})

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if !errors.Is(err, core.ErrLeaseLost) || !strings.Contains(err.Error(), "track not found for update") {
		t.Errorf("Execute = %v, want ErrLeaseLost from the update step: the claim went with the track", err)
	}
	if len(store.objects) != 0 {
		t.Errorf("objects = %v, want the new file rolled back", store.objects)
	}
	if unexpected := errorsBesidesTheStep(logs.String()); unexpected != "" {
		t.Errorf("logged %q, want no error but the step's own: a deleted track is an expected end", unexpected)
	}
	if published.published != 1 {
		t.Errorf("published %d events, want only the start", published.published)
	}
}

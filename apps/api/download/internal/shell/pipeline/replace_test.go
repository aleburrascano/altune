package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/music"
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

func TestReplaceGated_AnUnprobedFileGetsNoLengthRescue(t *testing.T) {
	const recording = "mb-blinding"
	served := seedReadyTrack(t)
	source := &offeringSource{found: []core.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=fanUploadAA",
		downloadtest.WithTitle("The Weeknd - Blinding Lights"),
		downloadtest.WithChannel("Some Fan"),
		downloadtest.WithKind(core.KindUpload),
		downloadtest.WithDuration(285),
		downloadtest.WithCategories([]string{"Music"}),
	)}}
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: served.ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: served.store, Workspace: scratchfiles.New(), Verification: resolving(&resolver{identity: core.ResolvedRecording{MBID: recording, MBIDs: []core.MBID{recording}}},
		verifiedBy(&identifier{match: core.RecordingMatch{FingerprintID: "ac-1", Results: []core.FingerprintHit{
			{Score: 0.97, Recordings: []core.LinkedRecording{{MBID: recording}}},
		}}})), Stages: noStages(deletingFrom(served.store))})
	snapshot, err := served.ledger.Get(t.Context(), served.trackID, served.userID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	gate := matching.ReplacementGate{Current: core.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}

	_, err = svc.ReplaceGated(t.Context(), core.AcquisitionJob{UserID: served.userID}, snapshot, gate)

	if !errors.Is(err, matching.ErrNotAnUpgrade) {
		t.Fatalf("ReplaceGated = %v, want ErrNotAnUpgrade: the source's claimed 285 s was never measured", err)
	}
	if !source.tried("https://www.youtube.com/watch?v=fanUploadAA") {
		t.Fatalf("the fan upload was never fetched, so the gate never judged it; tried %v", source.fetches())
	}
	if got, _ := served.ledger.Track(served.trackID); got.AudioRef == nil || *got.AudioRef != served.originalRef {
		t.Errorf("audio ref = %v, want the original %q kept", got.AudioRef, served.originalRef)
	}
}

func TestReplaceGated_ATransientOutageBelowTheCapIsNotRetried(t *testing.T) {
	f := newReplaceFixture(t, transientSearchError(), 1)
	snapshot, err := f.ledger.Get(t.Context(), f.track.ID, f.userId)
	if err != nil || snapshot == nil {
		t.Fatalf("load track: snapshot = %v, err = %v", snapshot, err)
	}
	_, err = f.svc.ReplaceGated(t.Context(), f.run, snapshot, matching.ReplacementGate{})

	if err == nil || errors.Is(err, pipeline.ErrAcquisitionRetryable) {
		t.Errorf("err = %v, want a terminal failure: the upgrade lane keeps its own retry policy", err)
	}
}

func TestReplaceGated_AMuxedFallbackIsSwappedForTheAudioOnlyStreamOfTheSameSource(t *testing.T) {
	book, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	ledger := &completionRecordingLedger{LibraryTracks: book}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(audioOnlyOfTheStoredSource{}), AudioStore: store}, withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding", MBIDs: []core.MBID{"mb-blinding"}}}), withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(core.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}))
	track, err := ledger.Get(t.Context(), trackId, userId)
	if err != nil || track == nil {
		t.Fatalf("load track: %v %v", track, err)
	}
	gate := matching.ReplacementGate{
		Current:   core.GradeA,
		Stored:    core.SourceFormat{ID: "18", Codec: "mp4a.40.2", Kbps: 96},
		FloorKbps: 112,
	}

	if _, err := svc.ReplaceGated(t.Context(), core.AcquisitionJob{UserID: userId}, track, gate); err != nil {
		t.Fatalf("ReplaceGated: %v, want the 140 stream at 130 kbps admitted over the stored format 18 at 96", err)
	}

	if row := downloadtest.CommittedTrack(t, book, trackId); row.AudioRef == nil || *row.AudioRef == originalRef {
		t.Fatalf("audio_ref = %v, want the swap committed to a new ref", row.AudioRef)
	}
	if len(ledger.completed) != 1 {
		t.Fatalf("completions = %d, want 1", len(ledger.completed))
	}
	done := ledger.completed[0]
	var stored struct {
		SourceFormatID string `json:"source_format_id"`
		SourceKbps     int    `json:"source_kbps"`
	}
	if err := json.Unmarshal(done.Evidence, &stored); err != nil {
		t.Fatalf("evidence %s: %v", done.Evidence, err)
	}
	if stored.SourceFormatID != "140" || stored.SourceKbps != 130 {
		t.Errorf("evidence = %+v, want the fetched format 140 at 130 kbps", stored)
	}
	if slices.Contains(done.RejectedSourceKeys, sourcekey.Of(lowBitrateStoredSource)) {
		t.Errorf("rejected keys = %v, want the stored source left out: the upgrade refetches it", done.RejectedSourceKeys)
	}
}

func TestReplaceGated_AFileThatFitsTheCatalogLengthReplacesAStoredEditAtTheSameGrade(t *testing.T) {
	book, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	ledger := &completionRecordingLedger{LibraryTracks: book}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(fullLengthAlbumCut{}), AudioStore: store}, withServiceProber(&queueProber{durations: []float64{285, 285, 285}}), withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding", MBIDs: []core.MBID{"mb-blinding"}}}), withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(core.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}))
	track, err := ledger.Get(t.Context(), trackId, userId)
	if err != nil || track == nil {
		t.Fatalf("load track: %v %v", track, err)
	}
	track.CatalogDuration = music.KnownTrackLength(285)
	gate := matching.ReplacementGate{Current: core.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(231)}

	if _, err := svc.ReplaceGated(t.Context(), core.AcquisitionJob{UserID: userId}, track, gate); err != nil {
		t.Fatalf("ReplaceGated: %v, want the 285 s file admitted over the 231 s edit", err)
	}

	if row := downloadtest.CommittedTrack(t, book, trackId); row.AudioRef == nil || *row.AudioRef == originalRef {
		t.Fatalf("audio_ref = %v, want the swap committed to a new ref", row.AudioRef)
	}
	if len(ledger.completed) != 1 || ledger.completed[0].Duration.Seconds() != 285 {
		t.Errorf("completions = %+v, want one carrying the 285 s length", ledger.completed)
	}
}

func TestReplaceGated_ASameGradeFileIsRefusedWhenTheLengthRescueDoesNotHold(t *testing.T) {
	cases := []struct {
		name string
		gate matching.ReplacementGate
	}{
		{"the stored file already fits the catalog length", matching.ReplacementGate{Current: core.GradeB, CatalogLength: music.KnownTrackLength(285), StoredLength: music.KnownTrackLength(284)}},
		{"the fetched 285 s file misses a 195 s catalog length", matching.ReplacementGate{Current: core.GradeB, CatalogLength: music.KnownTrackLength(195), StoredLength: music.KnownTrackLength(292)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			book, store, userId, trackId, originalRef := seedReadyTrackWith(t)
			ledger := &completionRecordingLedger{LibraryTracks: book}
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(fullLengthAlbumCut{}), AudioStore: store}, withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding", MBIDs: []core.MBID{"mb-blinding"}}}), withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(core.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}), withServiceProber(&queueProber{durations: []float64{285, 285, 285}}))
			track, err := ledger.Get(t.Context(), trackId, userId)
			if err != nil || track == nil {
				t.Fatalf("load track: %v %v", track, err)
			}

			if _, err := svc.ReplaceGated(t.Context(), core.AcquisitionJob{UserID: userId}, track, tc.gate); !errors.Is(err, matching.ErrNotAnUpgrade) {
				t.Fatalf("ReplaceGated = %v, want ErrNotAnUpgrade for the same-grade 285 s file", err)
			}

			if row := downloadtest.CommittedTrack(t, book, trackId); row.AudioRef == nil || *row.AudioRef != originalRef {
				t.Errorf("audio_ref = %v, want the original %q kept", row.AudioRef, originalRef)
			}
			if len(ledger.completed) != 0 {
				t.Errorf("completions = %+v, want none", ledger.completed)
			}
		})
	}
}

package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const pipelineFloorKbps = 112

var pipelineNow = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

type formattedSource struct {
	downloadtest.FreshAudioSource
	format core.SourceFormat
}

func (s formattedSource) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.mp3")
	fetched, err := fetchedFrom(path, writeFixture(path, []byte("new bytes")))
	fetched.Format = s.format
	return fetched, err
}

type upgradeSource struct {
	audioOnlyOfTheStoredSource
	format core.SourceFormat
}

func (s upgradeSource) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	fetched, err := s.audioOnlyOfTheStoredSource.Fetch(ctx, c, outDir)
	fetched.Format = s.format
	return fetched, err
}

func pipelineServiceOptions() []any {
	return []any{
		withServiceNow(func() time.Time { return pipelineNow }),
		withTestLowBitrateFloor(pipelineFloorKbps),
		withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding", MBIDs: []core.MBID{"mb-blinding"}}}),
		withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(core.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}),
	}
}

func byName(events []core.PipelineEvent) map[core.PipelineEventName]core.PipelineEvent {
	out := map[core.PipelineEventName]core.PipelineEvent{}
	for _, event := range events {
		out[event.Name] = event
	}
	return out
}

func field(event core.PipelineEvent, key string) string {
	return strings.Trim(string(event.Fields[key]), `"`)
}

func requireFields(t *testing.T, event core.PipelineEvent, want map[string]string) {
	t.Helper()
	for key, value := range want {
		if got := field(event, key); got != value {
			t.Errorf("%s %s = %q, want %q (fields %v)", event.Name, key, got, value, event.Fields)
		}
	}
}

func acquireWithFormat(t *testing.T, format core.SourceFormat) (*memory.Ledger, ids.UserId, ids.TrackId) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	ledger.Seed(track)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(formattedSource{format: format}), AudioStore: &bytesAudioStore{objects: map[core.AudioRef]string{}}}, pipelineServiceOptions()...)
	if err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	return ledger, userId, track.ID
}

func TestPipelineEvents_AcquireOfALowBitrateMuxedFallback(t *testing.T) {
	ledger, userId, trackId := acquireWithFormat(t, core.SourceFormat{ID: core.MuxedFallbackFormatID, Codec: "mp4a.40.2", Kbps: 96})
	events := byName(ledger.StagedEvents())

	t.Run("[grade_written] carries the grade, the fingerprint and the verified flag", func(t *testing.T) {
		checkGradeWritten(t, events, core.AcquisitionJob{UserID: userId, TrackID: trackId})
	})
	t.Run("[source_format_written] marks the muxed fallback and names the codec and rate", func(t *testing.T) {
		event := requireEvent(t, events, core.PipelineSourceFormatWritten)
		requireFields(t, event, map[string]string{"muxed_fallback": "true", "source_kbps": "96", "source_codec": "aac"})
	})
	t.Run("[length_measured] says whether the target length is known", func(t *testing.T) {
		requireKeys(t, requireEvent(t, events, core.PipelineLengthMeasured), "target_known", "length_agrees")
	})
	t.Run("[version_checked] records the title label and the version verdict", func(t *testing.T) {
		event := requireEvent(t, events, core.PipelineVersionChecked)
		requireFields(t, event, map[string]string{"title_label": "none", "version_ok": "true"})
	})
	t.Run("[track_below_floor] fires on the first acquire of a track below the floor", func(t *testing.T) {
		event := requireEvent(t, events, core.PipelineTrackBelowFloor)
		if event.Correlation != core.UpgradeJourney(trackId) {
			t.Errorf("correlation = %v, want the track's upgrade journey", event.Correlation)
		}
	})
	t.Run("[upgrade_stored] stays silent for an acquire", func(t *testing.T) {
		if _, ok := events[core.PipelineUpgradeStored]; ok {
			t.Error("upgrade_stored emitted by an acquire")
		}
	})
}

func requireEvent(t *testing.T, events map[core.PipelineEventName]core.PipelineEvent, name core.PipelineEventName) core.PipelineEvent {
	t.Helper()
	event, ok := events[name]
	if !ok {
		t.Fatalf("no %s among %v", name, events)
	}
	return event
}

func requireKeys(t *testing.T, event core.PipelineEvent, keys ...string) {
	t.Helper()
	for _, key := range keys {
		if _, ok := event.Fields[key]; !ok {
			t.Errorf("%s lacks %s: %v", event.Name, key, event.Fields)
		}
	}
}

func checkGradeWritten(t *testing.T, events map[core.PipelineEventName]core.PipelineEvent, job core.AcquisitionJob) {
	t.Helper()
	event := requireEvent(t, events, core.PipelineGradeWritten)
	if event.UserID != job.UserID || event.TrackID != job.TrackID {
		t.Errorf("event belongs to %v/%v, want %v/%v", event.UserID, event.TrackID, job.UserID, job.TrackID)
	}
	requireFields(t, event, map[string]string{"elapsed_ms": "0"})
	requireKeys(t, event, "grade", "fingerprint_result", "source_kind", "verified", "contradicted")
}

func TestPipelineEvents_AcquireAtOrAboveTheFloorIsNotBelowIt(t *testing.T) {
	ledger, _, _ := acquireWithFormat(t, core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})
	events := byName(ledger.StagedEvents())

	t.Run("[track_below_floor] stays silent", func(t *testing.T) {
		if _, ok := events[core.PipelineTrackBelowFloor]; ok {
			t.Error("track_below_floor emitted for a 130 kbps file over a 112 floor")
		}
	})
	t.Run("[source_format_written] reports no muxed fallback", func(t *testing.T) {
		requireFields(t, events[core.PipelineSourceFormatWritten], map[string]string{"muxed_fallback": "false"})
	})
}

func storedLowBitrate() json.RawMessage {
	return downloadtest.StoredEvidence(core.AcquisitionEvidence{SourceFormatID: "18", SourceKbps: 96})
}

func seedStoredEvidence(t *testing.T, stored json.RawMessage) (*memory.Ledger, *bytesAudioStore, ids.UserId, ids.TrackId) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	ref := pipeline.BuildAudioRef(trackRefOf(track), "audio.mp3")
	downloadtest.MakeReady(&track, ref)
	useSource(&track, lowBitrateStoredSource)
	track.Evidence = stored
	return memory.NewLedger(track), &bytesAudioStore{objects: map[core.AudioRef]string{ref: "original bytes"}}, userId, track.ID
}

func upgradeOnce(t *testing.T, stored json.RawMessage, format core.SourceFormat) (*memory.Ledger, ids.TrackId) {
	t.Helper()
	ledger, store, userId, trackId := seedStoredEvidence(t, stored)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(upgradeSource{format: format}), AudioStore: store}, pipelineServiceOptions()...)
	track, err := ledger.Get(t.Context(), trackId, userId)
	if err != nil || track == nil {
		t.Fatalf("load track: %v %v", track, err)
	}
	gate := matching.ReplacementGate{Current: core.GradeB, Stored: core.SourceFormat{ID: "18", Kbps: 96}, FloorKbps: pipelineFloorKbps}
	if _, err := svc.ReplaceGated(t.Context(), core.AcquisitionJob{UserID: userId}, track, gate); err != nil {
		t.Fatalf("ReplaceGated: %v", err)
	}
	return ledger, trackId
}

func TestPipelineEvents_AnUpgradeOfALowBitrateFileReportsItsAttemptsAndItsTime(t *testing.T) {
	ledger, trackId := upgradeOnce(t,
		downloadtest.StoredEvidenceWithProgress(
			core.AcquisitionEvidence{SourceFormatID: "18", SourceKbps: 96, CompletedAt: pipelineNow.Add(-90 * time.Second)},
			downloadtest.UpgradeProgress{Tries: 2, TriedAt: pipelineNow.Add(-7 * 24 * time.Hour), LastOutcome: "no_better_source"}),
		core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})
	events := byName(ledger.StagedEvents())

	t.Run("[upgrade_stored] counts the attempt, names the cooldown and times the improvement", func(t *testing.T) {
		event, ok := events[core.PipelineUpgradeStored]
		if !ok {
			t.Fatalf("no upgrade_stored in %v", ledger.StagedEvents())
		}
		requireFields(t, event, map[string]string{"upgrade_attempts": "3", "cooldown_reason": "no_better_source", "better_ms": "90000"})
		if event.Correlation != core.UpgradeJourney(trackId) {
			t.Errorf("correlation = %v, want the track's upgrade journey", event.Correlation)
		}
	})
	t.Run("[track_below_floor] stays silent for an upgrade", func(t *testing.T) {
		if _, ok := events[core.PipelineTrackBelowFloor]; ok {
			t.Error("track_below_floor emitted by an upgrade")
		}
	})
}

func TestPipelineEvents_UpgradeWithNoHistoryHasNoCooldownAndNoBetterMsWithoutAWriteTime(t *testing.T) {
	ledger, _ := upgradeOnce(t, storedLowBitrate(), core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})

	t.Run("[upgrade_stored] is the first attempt with no cooldown", func(t *testing.T) {
		event, ok := byName(ledger.StagedEvents())[core.PipelineUpgradeStored]
		if !ok {
			t.Fatal("no upgrade_stored")
		}
		requireFields(t, event, map[string]string{"upgrade_attempts": "1", "cooldown_reason": "none"})
		if _, ok := event.Fields["better_ms"]; ok {
			t.Errorf("better_ms = %s without a stored write time", event.Fields["better_ms"])
		}
	})
}

func TestPipelineEvents_AnUpgradeThatStaysBelowTheFloorStoresNothingUpgraded(t *testing.T) {
	ledger, _ := upgradeOnce(t, storedLowBitrate(), core.SourceFormat{ID: "139", Codec: "mp4a.40.5", Kbps: 100})

	t.Run("[upgrade_stored] stays silent", func(t *testing.T) {
		if _, ok := byName(ledger.StagedEvents())[core.PipelineUpgradeStored]; ok {
			t.Error("upgrade_stored emitted for a file still below the floor")
		}
	})
}

func TestPipelineEvents_AReplaceIsNeitherAnAcquireNorAnUpgrade(t *testing.T) {
	ledger, store, userId, trackId := seedStoredEvidence(t, storedLowBitrate())
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(formattedSource{format: core.SourceFormat{ID: core.MuxedFallbackFormatID, Kbps: 96}}), AudioStore: store}, pipelineServiceOptions()...)
	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	t.Run("[track_below_floor] and [upgrade_stored] stay silent", func(t *testing.T) {
		events := byName(ledger.StagedEvents())
		for _, name := range []core.PipelineEventName{core.PipelineTrackBelowFloor, core.PipelineUpgradeStored} {
			if _, ok := events[name]; ok {
				t.Errorf("%s emitted by a replace", name)
			}
		}
		if _, ok := events[core.PipelineGradeWritten]; !ok {
			t.Error("a replace still writes a grade")
		}
	})
}

func TestPipelineEvents_ACompletionThatFailsStagesNoEvent(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	ledger.Seed(track)
	ledger.FailWrites(errors.New("disk full"))
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(formattedSource{format: core.SourceFormat{ID: "140", Kbps: 130}}), AudioStore: &bytesAudioStore{objects: map[core.AudioRef]string{}}}, withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding", MBIDs: []core.MBID{"mb-blinding"}}}), withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(core.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}))

	t.Run("[grade_written] is not staged for a completion that was not stored", func(t *testing.T) {
		if err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err == nil {
			t.Fatal("Execute succeeded over a failing ledger write")
		}
		if got := ledger.StagedEvents(); len(got) != 0 {
			t.Errorf("staged %d events for a rolled-back completion, want none", len(got))
		}
	})
}

func TestPipelineEvents_ARepeatedCompletionStagesEachEventOnce(t *testing.T) {
	ledger, userId, trackId := acquireWithFormat(t, core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})
	staged := ledger.StagedEvents()

	if err := ledger.Complete(t.Context(), core.TrackClaim{TrackID: trackId, UserID: userId, Number: core.NoClaim}, core.Completion{AudioRef: *downloadtest.CommittedTrack(t, ledger, trackId).AudioRef, Events: staged}); err != nil {
		t.Logf("second completion: %v", err)
	}

	t.Run("[grade_written] has one event id per track and subject", func(t *testing.T) {
		if got := len(ledger.StagedEvents()); got != len(staged) {
			t.Errorf("staged %d events after a repeat, want %d", got, len(staged))
		}
	})
}

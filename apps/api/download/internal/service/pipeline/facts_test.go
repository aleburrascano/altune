package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/matching"
	"altune/api/download/internal/service/pipeline"
	"altune/api/shared/ids"
	"context"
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
	format domain.SourceFormat
}

func (s formattedSource) Fetch(_ context.Context, _ domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.mp3")
	fetched, err := fetchedFrom(path, writeFixture(path, []byte("new bytes")))
	fetched.Format = s.format
	return fetched, err
}

type upgradeSource struct {
	audioOnlyOfTheStoredSource
	format domain.SourceFormat
}

func (s upgradeSource) Fetch(ctx context.Context, c domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	fetched, err := s.audioOnlyOfTheStoredSource.Fetch(ctx, c, outDir)
	fetched.Format = s.format
	return fetched, err
}

func pipelineServiceOptions() []any {
	return []any{
		withServiceNow(func() time.Time { return pipelineNow }),
		withTestLowBitrateFloor(pipelineFloorKbps),
		withServiceResolver(&stubResolver{identity: domain.ResolvedRecording{MBID: "mb-blinding", MBIDs: []domain.MBID{"mb-blinding"}}}),
		withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(domain.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}),
	}
}

func byName(events []domain.PipelineEvent) map[domain.PipelineEventName]domain.PipelineEvent {
	out := map[domain.PipelineEventName]domain.PipelineEvent{}
	for _, event := range events {
		out[event.Name] = event
	}
	return out
}

func field(event domain.PipelineEvent, key string) string {
	return strings.Trim(string(event.Fields[key]), `"`)
}

func requireField(t *testing.T, event domain.PipelineEvent, key, want string) {
	t.Helper()
	if got := field(event, key); got != want {
		t.Errorf("%s %s = %q, want %q (fields %v)", event.Name, key, got, want, event.Fields)
	}
}

func acquireWithFormat(t *testing.T, format domain.SourceFormat) (*memory.Ledger, ids.UserId, ids.TrackId) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(userId, "Blinding Lights", "The Weeknd", "After Hours")
	ledger.Seed(track)
	svc := newTestAcquireService(ledger, pipeline.NewSourceRegistry(formattedSource{format: format}), &bytesAudioStore{objects: map[string]string{}}, pipelineServiceOptions()...)
	if err := svc.Execute(t.Context(), domain.AcquisitionJob{UserID: userId, TrackID: track.ID}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	return ledger, userId, track.ID
}

func TestPipelineEvents_AcquireOfALowBitrateMuxedFallback(t *testing.T) {
	ledger, userId, trackId := acquireWithFormat(t, domain.SourceFormat{ID: domain.MuxedFallbackFormatID, Codec: "mp4a.40.2", Kbps: 96})
	events := byName(ledger.StagedEvents())

	t.Run("[grade_written] carries the grade, the fingerprint and the verified flag", func(t *testing.T) {
		checkGradeWritten(t, events, userId, trackId)
	})
	t.Run("[source_format_written] marks the muxed fallback and names the codec and rate", func(t *testing.T) {
		event := requireEvent(t, events, domain.PipelineSourceFormatWritten)
		requireField(t, event, "muxed_fallback", "true")
		requireField(t, event, "source_kbps", "96")
		requireField(t, event, "source_codec", "aac")
	})
	t.Run("[length_measured] says whether the target length is known", func(t *testing.T) {
		requireKeys(t, requireEvent(t, events, domain.PipelineLengthMeasured), "target_known", "length_agrees")
	})
	t.Run("[version_checked] records the title label and the version verdict", func(t *testing.T) {
		event := requireEvent(t, events, domain.PipelineVersionChecked)
		requireField(t, event, "title_label", "none")
		requireField(t, event, "version_ok", "true")
	})
	t.Run("[track_below_floor] fires on the first acquire of a track below the floor", func(t *testing.T) {
		event := requireEvent(t, events, domain.PipelineTrackBelowFloor)
		if event.Correlation != domain.UpgradeJourney(trackId) {
			t.Errorf("correlation = %v, want the track's upgrade journey", event.Correlation)
		}
	})
	t.Run("[upgrade_stored] stays silent for an acquire", func(t *testing.T) {
		if _, ok := events[domain.PipelineUpgradeStored]; ok {
			t.Error("upgrade_stored emitted by an acquire")
		}
	})
}

func requireEvent(t *testing.T, events map[domain.PipelineEventName]domain.PipelineEvent, name domain.PipelineEventName) domain.PipelineEvent {
	t.Helper()
	event, ok := events[name]
	if !ok {
		t.Fatalf("no %s among %v", name, events)
	}
	return event
}

func requireKeys(t *testing.T, event domain.PipelineEvent, keys ...string) {
	t.Helper()
	for _, key := range keys {
		if _, ok := event.Fields[key]; !ok {
			t.Errorf("%s lacks %s: %v", event.Name, key, event.Fields)
		}
	}
}

func checkGradeWritten(t *testing.T, events map[domain.PipelineEventName]domain.PipelineEvent, userId ids.UserId, trackId ids.TrackId) {
	t.Helper()
	event := requireEvent(t, events, domain.PipelineGradeWritten)
	if event.UserID != userId || event.TrackID != trackId {
		t.Errorf("event belongs to %v/%v, want %v/%v", event.UserID, event.TrackID, userId, trackId)
	}
	requireField(t, event, "elapsed_ms", "0")
	requireKeys(t, event, "grade", "fingerprint_result", "source_kind", "verified", "contradicted")
}

func TestPipelineEvents_AcquireAtOrAboveTheFloorIsNotBelowIt(t *testing.T) {
	ledger, _, _ := acquireWithFormat(t, domain.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})
	events := byName(ledger.StagedEvents())

	t.Run("[track_below_floor] stays silent", func(t *testing.T) {
		if _, ok := events[domain.PipelineTrackBelowFloor]; ok {
			t.Error("track_below_floor emitted for a 130 kbps file over a 112 floor")
		}
	})
	t.Run("[source_format_written] reports no muxed fallback", func(t *testing.T) {
		requireField(t, events[domain.PipelineSourceFormatWritten], "muxed_fallback", "false")
	})
}

func seedStoredEvidence(t *testing.T, raw string) (*memory.Ledger, *bytesAudioStore, ids.UserId, ids.TrackId) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(userId, "Blinding Lights", "The Weeknd", "After Hours")
	ref := pipeline.BuildAudioRef(trackRefOf(track), "audio.mp3")
	downloadtest.MakeReady(&track, ref)
	useSource(&track, lowBitrateStoredSource)
	track.Evidence = []byte(raw)
	return memory.NewLedger(track), &bytesAudioStore{objects: map[string]string{ref: "original bytes"}}, userId, track.ID
}

func upgradeOnce(t *testing.T, evidenceJSON string, format domain.SourceFormat) (*memory.Ledger, ids.TrackId) {
	t.Helper()
	ledger, store, userId, trackId := seedStoredEvidence(t, evidenceJSON)
	svc := newTestAcquireService(ledger, pipeline.NewSourceRegistry(upgradeSource{format: format}), store, pipelineServiceOptions()...)
	track, err := ledger.Get(t.Context(), trackId, userId)
	if err != nil || track == nil {
		t.Fatalf("load track: %v %v", track, err)
	}
	gate := matching.ReplacementGate{Current: domain.GradeB, Stored: domain.SourceFormat{ID: "18", Kbps: 96}, FloorKbps: pipelineFloorKbps}
	if _, err := svc.ReplaceGated(t.Context(), domain.AcquisitionJob{UserID: userId}, track, gate); err != nil {
		t.Fatalf("ReplaceGated: %v", err)
	}
	return ledger, trackId
}

func TestPipelineEvents_UpgradeOfALowBitrateFile(t *testing.T) {
	written := pipelineNow.Add(-90 * time.Second).Format(time.RFC3339)
	ledger, trackId := upgradeOnce(t,
		`{"source_format_id":"18","source_kbps":96,"completed_at":"`+written+`","upgrade_tried_at":"2026-12-11T10:00:00Z","upgrade_tries":2,"upgrade_last_outcome":"no_better_source"}`,
		domain.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})
	events := byName(ledger.StagedEvents())

	t.Run("[upgrade_stored] counts the attempt, names the cooldown and times the improvement", func(t *testing.T) {
		event, ok := events[domain.PipelineUpgradeStored]
		if !ok {
			t.Fatalf("no upgrade_stored in %v", ledger.StagedEvents())
		}
		requireField(t, event, "upgrade_attempts", "3")
		requireField(t, event, "cooldown_reason", "no_better_source")
		requireField(t, event, "better_ms", "90000")
		if event.Correlation != domain.UpgradeJourney(trackId) {
			t.Errorf("correlation = %v, want the track's upgrade journey", event.Correlation)
		}
	})
	t.Run("[track_below_floor] stays silent for an upgrade", func(t *testing.T) {
		if _, ok := events[domain.PipelineTrackBelowFloor]; ok {
			t.Error("track_below_floor emitted by an upgrade")
		}
	})
}

func TestPipelineEvents_UpgradeWithNoHistoryHasNoCooldownAndNoBetterMsWithoutAWriteTime(t *testing.T) {
	ledger, _ := upgradeOnce(t, `{"source_format_id":"18","source_kbps":96}`, domain.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})

	t.Run("[upgrade_stored] is the first attempt with no cooldown", func(t *testing.T) {
		event, ok := byName(ledger.StagedEvents())[domain.PipelineUpgradeStored]
		if !ok {
			t.Fatal("no upgrade_stored")
		}
		requireField(t, event, "upgrade_attempts", "1")
		requireField(t, event, "cooldown_reason", "none")
		if _, ok := event.Fields["better_ms"]; ok {
			t.Errorf("better_ms = %s without a stored write time", event.Fields["better_ms"])
		}
	})
}

func TestPipelineEvents_AnUpgradeThatStaysBelowTheFloorStoresNothingUpgraded(t *testing.T) {
	ledger, _ := upgradeOnce(t, `{"source_format_id":"18","source_kbps":96}`, domain.SourceFormat{ID: "139", Codec: "mp4a.40.5", Kbps: 100})

	t.Run("[upgrade_stored] stays silent", func(t *testing.T) {
		if _, ok := byName(ledger.StagedEvents())[domain.PipelineUpgradeStored]; ok {
			t.Error("upgrade_stored emitted for a file still below the floor")
		}
	})
}

func TestPipelineEvents_AReplaceIsNeitherAnAcquireNorAnUpgrade(t *testing.T) {
	ledger, store, userId, trackId := seedStoredEvidence(t, `{"source_format_id":"18","source_kbps":96}`)
	svc := newTestAcquireService(ledger, pipeline.NewSourceRegistry(formattedSource{format: domain.SourceFormat{ID: domain.MuxedFallbackFormatID, Kbps: 96}}), store, pipelineServiceOptions()...)
	if err := svc.ExecuteReplace(t.Context(), domain.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	t.Run("[track_below_floor] and [upgrade_stored] stay silent", func(t *testing.T) {
		events := byName(ledger.StagedEvents())
		for _, name := range []domain.PipelineEventName{domain.PipelineTrackBelowFloor, domain.PipelineUpgradeStored} {
			if _, ok := events[name]; ok {
				t.Errorf("%s emitted by a replace", name)
			}
		}
		if _, ok := events[domain.PipelineGradeWritten]; !ok {
			t.Error("a replace still writes a grade")
		}
	})
}

func TestPipelineEvents_ACompletionThatFailsStagesNoEvent(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(userId, "Blinding Lights", "The Weeknd", "After Hours")
	ledger.Seed(track)
	ledger.FailWrites(errors.New("disk full"))
	svc := newTestAcquireService(ledger, pipeline.NewSourceRegistry(formattedSource{format: domain.SourceFormat{ID: "140", Kbps: 130}}), &bytesAudioStore{objects: map[string]string{}},
		withServiceResolver(&stubResolver{identity: domain.ResolvedRecording{MBID: "mb-blinding", MBIDs: []domain.MBID{"mb-blinding"}}}),
		withServiceIdentifier(&stubIdentifier{match: inPlaceMatch(domain.LinkedRecording{MBID: "mb-blinding", Title: "Blinding Lights", Artists: []string{"The Weeknd"}})}),
	)

	t.Run("[grade_written] is not staged for a completion that was not stored", func(t *testing.T) {
		if err := svc.Execute(t.Context(), domain.AcquisitionJob{UserID: userId, TrackID: track.ID}); err == nil {
			t.Fatal("Execute succeeded over a failing ledger write")
		}
		if got := ledger.StagedEvents(); len(got) != 0 {
			t.Errorf("staged %d events for a rolled-back completion, want none", len(got))
		}
	})
}

func TestPipelineEvents_ARepeatedCompletionStagesEachEventOnce(t *testing.T) {
	ledger, userId, trackId := acquireWithFormat(t, domain.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130})
	staged := ledger.StagedEvents()

	if err := ledger.Complete(t.Context(), trackId, userId, 0, domain.Completion{AudioRef: *downloadtest.CommittedTrack(t, ledger, trackId).AudioRef, Events: staged}); err != nil {
		t.Logf("second completion: %v", err)
	}

	t.Run("[grade_written] has one event id per track and subject", func(t *testing.T) {
		if got := len(ledger.StagedEvents()); got != len(staged) {
			t.Errorf("staged %d events after a repeat, want %d", got, len(staged))
		}
	})
}

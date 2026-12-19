package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
)

const (
	servingRef core.AudioRef = "u/the weeknd/blinding lights.mp3"
	freshRef   core.AudioRef = "u/the weeknd/blinding lights (2).mp3"
)

func pendingTrack() memory.LedgerTrack {
	return memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
	}}
}

func readyTrack() memory.LedgerTrack {
	track := pendingTrack()
	ref := servingRef
	track.Status, track.AudioRef, track.Streamable = core.TrackReady, &ref, true
	return track
}

func failedTrack() memory.LedgerTrack {
	track := pendingTrack()
	track.Status, track.FailureReason = core.TrackFailed, string(music.FailureNoMatchFound)
	return track
}

func committed(t *testing.T, l *memory.Ledger, id ids.TrackId) memory.LedgerTrack {
	t.Helper()
	track, ok := l.Track(id)
	if !ok {
		t.Fatalf("track %s is not in the ledger", id)
	}
	return track
}

func unclaimed(track memory.LedgerTrack) core.TrackClaim {
	return core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}
}

func TestLedger_GetReturnsTheSeededTrackToItsOwnerOnly(t *testing.T) {
	track := readyTrack()
	ledger := memory.NewLedger(track)

	got, err := ledger.Get(t.Context(), track.ID, track.UserId)
	if err != nil || got == nil || got.Title != "Blinding Lights" || !got.Streamable || got.Version != 0 {
		t.Fatalf("Get = %+v, %v, want the seeded ready track, streamable at version 0", got, err)
	}
	if other, err := ledger.Get(t.Context(), track.ID, ids.NewUserId(ids.Real())); other != nil || !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Get as another user = %+v, %v, want ErrTrackNotFound", other, err)
	}
	if missing, err := ledger.Get(t.Context(), ids.NewTrackId(), track.UserId); missing != nil || !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Get of an unknown track = %+v, %v, want ErrTrackNotFound", missing, err)
	}
}

func TestLedger_ACallerCannotChangeTheLedgerThroughWhatItReadOrSeeded(t *testing.T) {
	track := pendingTrack()
	want := everyOptional(&track)
	track.RejectedSourceKeys = []core.SourceKey{"youtube:a"}
	track.CatalogSources = []core.CatalogSource{{Provider: "deezer", ExternalID: "1"}}
	track.Evidence = json.RawMessage(`{"grade":"a"}`)
	ledger := memory.NewLedger(track)
	track.RejectedSourceKeys[0], track.CatalogSources[0].Provider, track.Evidence[2] = "changed", "changed", 'X'
	overwriteOptionals(track)

	got, _ := ledger.Get(t.Context(), track.ID, track.UserId)
	got.RejectedSourceKeys[0], got.CatalogSources[0].Provider, got.Evidence[2] = "changed", "changed", 'X'
	overwriteOptionals(memory.LedgerTrack{TrackSnapshot: *got})
	read := committed(t, ledger, track.ID)
	read.RejectedSourceKeys[0], read.CatalogSources[0].Provider, read.Evidence[2] = "changed", "changed", 'X'
	overwriteOptionals(read)

	again := committed(t, ledger, track.ID)
	if fmt.Sprint(optionals(again)) != fmt.Sprint(want) {
		t.Errorf("optionals = %v, want the seeded %v", optionals(again), want)
	}
	if again.RejectedSourceKeys[0] != "youtube:a" || again.CatalogSources[0].Provider != "deezer" || string(again.Evidence) != `{"grade":"a"}` {
		t.Errorf("ledger track = %+v, want the seeded values untouched", again)
	}
}

func everyOptional(track *memory.LedgerTrack) []any {
	mbid, explicit := core.MBID("mbid"), true
	isrc, year, number, albumArtist, genre, ref, url := core.ISRC("ISRC"), 2020, 3, "The Weeknd", "pop", servingRef, "https://youtu.be/a"
	track.CatalogMBID, track.CatalogExplicit = &mbid, &explicit
	track.ISRC, track.Year, track.TrackNumber, track.AlbumArtist = &isrc, &year, &number, &albumArtist
	track.Genre, track.AudioRef, track.AudioSourceURL = &genre, &ref, &url
	return optionals(*track)
}

func optionals(track memory.LedgerTrack) []any {
	return []any{
		*track.CatalogMBID, *track.CatalogExplicit,
		*track.ISRC, *track.Year, *track.TrackNumber, *track.AlbumArtist, *track.Genre, *track.AudioRef, *track.AudioSourceURL,
	}
}

func overwriteOptionals(track memory.LedgerTrack) {
	*track.CatalogMBID, *track.CatalogExplicit = "x", false
	*track.ISRC, *track.Year, *track.TrackNumber, *track.AlbumArtist = "x", 1, 1, "x"
	*track.Genre, *track.AudioRef, *track.AudioSourceURL = "x", "x", "x"
}

func TestLedger_ACallerCannotChangeTheLedgerThroughThePointersItReadOrSeeded(t *testing.T) {
	track := pendingTrack()
	want := everyOptional(&track)
	ledger := memory.NewLedger(track)
	overwriteOptionals(track)

	got, _ := ledger.Get(t.Context(), track.ID, track.UserId)
	overwriteOptionals(memory.LedgerTrack{TrackSnapshot: *got})
	overwriteOptionals(committed(t, ledger, track.ID))

	if again := optionals(committed(t, ledger, track.ID)); fmt.Sprint(again) != fmt.Sprint(want) {
		t.Errorf("optionals = %v, want the seeded %v", again, want)
	}
}

func TestLedger_TrackReportsAnUnknownTrackAsMissing(t *testing.T) {
	if _, ok := memory.NewLedger().Track(ids.NewTrackId()); ok {
		t.Error("Track of an unknown id reports it as present")
	}
}

func TestLedger_CompleteMarksAPendingTrackReadyWithEverythingTheCompletionCarries(t *testing.T) {
	track := pendingTrack()
	track.RejectedSourceKeys = []core.SourceKey{"youtube:old"}
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{
		AudioRef: servingRef, Duration: trackLength(t, 201.5), ISRC: "USUG11904206", Provenance: music.ProvenanceVerified,
		RejectedSourceKeys: []core.SourceKey{"youtube:old", "youtube:new", ""}, SourceURL: "https://music.youtube.com/watch?v=a",
		Confidence: 0.9, Evidence: json.RawMessage(`{"grade":"a"}`),
	}))

	got := committed(t, ledger, track.ID)
	if got.Status != core.TrackReady || got.AudioRef == nil || *got.AudioRef != servingRef || !got.Streamable || got.Version != 1 {
		t.Errorf("track = %+v, want ready on %q at version 1", got, servingRef)
	}
	if got.StoredDuration.Seconds() != 201.5 || got.ISRC == nil || *got.ISRC != "USUG11904206" {
		t.Errorf("duration, isrc = %v, %v, want 201.5 and the resolved ISRC", got.StoredDuration.Seconds(), got.ISRC)
	}
	if got.Provenance != music.ProvenanceVerified || got.Confidence != 0.9 || string(got.Evidence) != `{"grade":"a"}` {
		t.Errorf("provenance, confidence, evidence = %q, %v, %s", got.Provenance, got.Confidence, got.Evidence)
	}
	if !slices.Equal(got.RejectedSourceKeys, []core.SourceKey{"youtube:old", "youtube:new"}) {
		t.Errorf("rejected keys = %v, want each non-empty key once", got.RejectedSourceKeys)
	}
	if got.AudioSourceURL == nil || *got.AudioSourceURL != "https://music.youtube.com/watch?v=a" {
		t.Errorf("source url = %v", got.AudioSourceURL)
	}
}

func TestLedger_CompleteLeavesWhatTheCompletionDoesNotCarry(t *testing.T) {
	track := pendingTrack()
	isrc, url, stored := core.ISRC("GBAAA8000001"), "https://www.youtube.com/watch?v=kept", trackLength(t, 180)
	track.ISRC, track.AudioSourceURL, track.StoredDuration = &isrc, &url, stored
	track.Provenance, track.Confidence, track.Evidence = music.ProvenanceCorroborated, 0.4, json.RawMessage(`{"grade":"b"}`)
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, ISRC: "USUG11904206", Provenance: "unknown"}))

	got := committed(t, ledger, track.ID)
	if *got.ISRC != isrc || *got.AudioSourceURL != url || got.StoredDuration != stored {
		t.Errorf("isrc, url, duration = %s, %s, %v, want the stored values kept", *got.ISRC, *got.AudioSourceURL, got.StoredDuration.Seconds())
	}
	if got.Provenance != music.ProvenanceCorroborated || got.Confidence != 0.4 || string(got.Evidence) != `{"grade":"b"}` {
		t.Errorf("provenance, confidence, evidence = %q, %v, %s, want the stored ones kept", got.Provenance, got.Confidence, got.Evidence)
	}
}

func TestLedger_ACompletionLengthAtTheCatalogsCapIsStored(t *testing.T) {
	const week = 7 * 24 * 60 * 60.0
	track := pendingTrack()
	ledger := memory.NewLedger(track)

	atTheCap, err := music.TrackLengthOf(week)
	if err != nil {
		t.Fatalf("TrackLengthOf(%v) = %v, want the cap itself accepted", week, err)
	}
	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, Duration: atTheCap}))

	if got := committed(t, ledger, track.ID); got.StoredDuration.Seconds() != week {
		t.Errorf("stored length = %v, want %v: the catalog's cap is inclusive", got.StoredDuration.Seconds(), week)
	}
}

func TestLedger_CompleteAdoptsTheISRCWhenTheTrackHasAnEmptyOne(t *testing.T) {
	track := pendingTrack()
	empty := core.ISRC("")
	track.ISRC = &empty
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, ISRC: "USUG11904206"}))

	if got := committed(t, ledger, track.ID); *got.ISRC != "USUG11904206" {
		t.Errorf("isrc = %q, want the resolved one", *got.ISRC)
	}
}

func TestLedger_CompleteCanMarkAReadyTrackReadyAgainOnItsOwnFile(t *testing.T) {
	track := readyTrack()
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef}))

	if got := committed(t, ledger, track.ID); got.Version != 1 {
		t.Errorf("version = %d, want the repeat to commit", got.Version)
	}
}

func TestLedger_CompleteOnAFailedTrackMarksItReadyAndClearsTheReason(t *testing.T) {
	track := failedTrack()
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef}))

	if got := committed(t, ledger, track.ID); got.Status != core.TrackReady || got.FailureReason != "" {
		t.Errorf("track = %+v, want ready with no failure reason", got)
	}
}

func TestLedger_CompleteRefusesAnotherFileOverAServingOneUnlessItReplaces(t *testing.T) {
	track := readyTrack()
	ledger := memory.NewLedger(track)

	err := ledger.Complete(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: freshRef})
	if !errors.Is(err, core.ErrIllegalTransition) {
		t.Fatalf("Complete with another file = %v, want ErrIllegalTransition", err)
	}
	if got := committed(t, ledger, track.ID); *got.AudioRef != servingRef || got.Version != 0 {
		t.Fatalf("track = %+v, want the serving file kept and nothing written", got)
	}

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: freshRef, ReplaceAudio: true}))
	if got := committed(t, ledger, track.ID); *got.AudioRef != freshRef {
		t.Errorf("audio ref = %q, want the replacement", *got.AudioRef)
	}
}

func TestLedger_AReplaceNeedsAServingFile(t *testing.T) {
	noFile := pendingTrack()
	noFile.Status = core.TrackReady
	for _, track := range []memory.LedgerTrack{pendingTrack(), failedTrack(), noFile} {
		ledger := memory.NewLedger(track)

		err := ledger.Complete(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: freshRef, ReplaceAudio: true})

		if !errors.Is(err, core.ErrIllegalTransition) || err.Error() == core.ErrIllegalTransition.Error() {
			t.Errorf("replace on %+v = %v, want an ErrIllegalTransition that names the operation", track, err)
		}
	}
}

func TestLedger_CompleteNeedsAnAudioRef(t *testing.T) {
	track := pendingTrack()
	ledger := memory.NewLedger(track)

	if err := ledger.Complete(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{}); err == nil {
		t.Error("Complete without an audio ref succeeded")
	}
	if got := committed(t, ledger, track.ID); got.Status != core.TrackPending || got.Version != 0 {
		t.Errorf("track = %+v, want it untouched", got)
	}
}

func TestLedger_ARelabelStoresTheRecordingActuallyStored(t *testing.T) {
	track := pendingTrack()
	isrc, year := core.ISRC("OLD000000001"), 2019
	track.ISRC, track.Year, track.CatalogDuration = &isrc, &year, trackLength(t, 200)
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, ISRC: "RESOLVED0001", Relabel: &core.TrackLabel{
		MBID: "remix-mbid", Title: "Blinding Lights (Remix)", Album: "Remixes", Year: 2020, ISRC: "REMIX0000001", Duration: trackLength(t, 222),
	}}))

	got := committed(t, ledger, track.ID)
	if got.Title != "Blinding Lights (Remix)" || got.Album != "Remixes" || *got.CatalogMBID != "remix-mbid" {
		t.Errorf("labels = %q %q %v, want the remix", got.Title, got.Album, got.CatalogMBID)
	}
	if *got.Year != 2020 || *got.ISRC != "REMIX0000001" || got.CatalogDuration.Seconds() != 222 {
		t.Errorf("year, isrc, length = %d %s %v, want the remix's", *got.Year, *got.ISRC, got.CatalogDuration.Seconds())
	}
}

func TestLedger_ARelabelWithoutOptionalsClearsThemAndTakesTheResolvedISRC(t *testing.T) {
	track := pendingTrack()
	isrc, year := core.ISRC("OLD000000001"), 2019
	track.ISRC, track.Year, track.CatalogDuration = &isrc, &year, trackLength(t, 200)
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, ISRC: "RESOLVED0001", Relabel: &core.TrackLabel{MBID: "m", Title: "T"}}))

	got := committed(t, ledger, track.ID)
	if got.Year != nil || got.CatalogDuration.Known() || got.ISRC == nil || *got.ISRC != "RESOLVED0001" {
		t.Errorf("year, length, isrc = %v %v %v, want no year or length and the resolved ISRC", got.Year, got.CatalogDuration.Seconds(), got.ISRC)
	}
}

func TestLedger_FailFailsOnlyAPendingTrack(t *testing.T) {
	track := pendingTrack()
	ledger := memory.NewLedger(track, readyTrack())

	if err := ledger.Fail(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, "no_match_found"); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	if got := committed(t, ledger, track.ID); got.Status != core.TrackFailed || got.FailureReason != "no_match_found" || got.Version != 1 {
		t.Errorf("track = %+v, want failed with the reason at version 1", got)
	}

	for _, settled := range []memory.LedgerTrack{readyTrack(), failedTrack()} {
		ledger.Seed(settled)
		err := ledger.Fail(t.Context(), core.TrackClaim{TrackID: settled.ID, UserID: settled.UserId, Number: core.NoClaim}, "download_failed")
		if !errors.Is(err, core.ErrIllegalTransition) {
			t.Errorf("Fail on %v = %v, want ErrIllegalTransition", settled.Status, err)
		}
		if got := committed(t, ledger, settled.ID); got.Version != 0 {
			t.Errorf("Fail on %v wrote version %d", settled.Status, got.Version)
		}
	}
}

func TestLedger_WritesToAnUnknownTrackOrAnotherUsersTrackAreNotFound(t *testing.T) {
	track := readyTrack()
	ledger := memory.NewLedger(track)
	stranger := ids.NewUserId(ids.Real())
	ctx := t.Context()

	for name, err := range map[string]error{
		"complete unknown":   ledger.Complete(ctx, core.TrackClaim{TrackID: ids.NewTrackId(), UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: servingRef}),
		"complete stranger":  ledger.Complete(ctx, core.TrackClaim{TrackID: track.ID, UserID: stranger, Number: core.NoClaim}, core.Completion{AudioRef: servingRef}),
		"fail stranger":      ledger.Fail(ctx, core.TrackClaim{TrackID: track.ID, UserID: stranger, Number: core.NoClaim}, "x"),
		"revert unknown":     ledger.RevertAt(ctx, core.TrackSnapshot{ID: ids.NewTrackId(), UserId: track.UserId}),
		"revert as stranger": ledger.RevertAt(ctx, core.TrackSnapshot{ID: track.ID, UserId: stranger}),
	} {
		if !errors.Is(err, core.ErrTrackNotFound) {
			t.Errorf("%s = %v, want ErrTrackNotFound", name, err)
		}
	}
}

func TestLedger_AWriterHoldingAnotherClaimHasLostTheLease(t *testing.T) {
	track := pendingTrack()
	track.ClaimNumber = 2
	ledger := memory.NewLedger(track)
	ctx := t.Context()

	completeErr := ledger.Complete(ctx, core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: 1}, core.Completion{AudioRef: servingRef})
	failErr := ledger.Fail(ctx, core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: 3}, "x")

	if !errors.Is(completeErr, core.ErrLeaseLost) || !errors.Is(failErr, core.ErrLeaseLost) {
		t.Errorf("stale writes = %v, %v, want ErrLeaseLost", completeErr, failErr)
	}
	if got := committed(t, ledger, track.ID); got.Version != 0 {
		t.Errorf("a stale writer committed version %d", got.Version)
	}
}

func TestLedger_TheLeaseHolderOrAWriterDeclaringNoClaimGoesThrough(t *testing.T) {
	cases := map[string]struct{ held, current core.ClaimNumber }{
		"lease holder":            {held: 2, current: 2},
		"no claim declared":       {held: core.NoClaim, current: 2},
		"a track no one claimed":  {held: 2, current: 0},
		"no claim on either side": {held: core.NoClaim, current: 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			track := pendingTrack()
			track.ClaimNumber = tc.current
			ledger := memory.NewLedger(track)

			if err := ledger.Fail(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: tc.held}, "x"); err != nil {
				t.Errorf("Fail = %v, want it to go through", err)
			}
		})
	}
}

func TestLedger_RevertAtRevertsAReadyOrFailedTrackAtItsSnapshotVersion(t *testing.T) {
	for _, track := range []memory.LedgerTrack{readyTrack(), failedTrack()} {
		track.ClaimNumber = 5
		ledger := memory.NewLedger(track)

		if err := ledger.RevertAt(t.Context(), track.TrackSnapshot); err != nil {
			t.Fatalf("RevertAt %v: %v", track.Status, err)
		}

		got := committed(t, ledger, track.ID)
		if got.Status != core.TrackPending || got.AudioRef != nil || got.FailureReason != "" || got.Version != 1 {
			t.Errorf("track = %+v, want pending with no file or reason at version 1", got)
		}
	}
}

func TestLedger_RevertAtAStaleVersionConflictsAndWritesNothing(t *testing.T) {
	track := readyTrack()
	ledger := memory.NewLedger(track)
	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef}))

	err := ledger.RevertAt(t.Context(), track.TrackSnapshot)

	if !errors.Is(err, memory.ErrVersionConflict) {
		t.Errorf("RevertAt stale = %v, want ErrVersionConflict", err)
	}
	if got := committed(t, ledger, track.ID); got.Status != core.TrackReady || got.Version != 1 {
		t.Errorf("track = %+v, want it left ready at version 1", got)
	}
}

func TestLedger_RevertAtAPendingTrackIsIllegal(t *testing.T) {
	track := pendingTrack()
	ledger := memory.NewLedger(track)

	if err := ledger.RevertAt(t.Context(), track.TrackSnapshot); !errors.Is(err, core.ErrIllegalTransition) {
		t.Errorf("RevertAt pending = %v, want ErrIllegalTransition", err)
	}
}

func TestLedger_AFailedWriteChangesNothing(t *testing.T) {
	writeErr := errors.New("db down")
	pending, ready := pendingTrack(), readyTrack()
	ledger := memory.NewLedger(pending, ready)
	ledger.FailWrites(writeErr)
	ctx := t.Context()

	for name, err := range map[string]error{
		"complete": ledger.Complete(ctx, core.TrackClaim{TrackID: pending.ID, UserID: pending.UserId, Number: core.NoClaim}, core.Completion{AudioRef: servingRef}),
		"fail":     ledger.Fail(ctx, core.TrackClaim{TrackID: pending.ID, UserID: pending.UserId, Number: core.NoClaim}, "x"),
		"revert":   ledger.RevertAt(ctx, ready.TrackSnapshot),
	} {
		if !errors.Is(err, writeErr) {
			t.Errorf("%s = %v, want the write error", name, err)
		}
	}
	if got := committed(t, ledger, pending.ID); got.Status != core.TrackPending || got.Version != 0 {
		t.Errorf("pending track = %+v, want it untouched", got)
	}
	if got := committed(t, ledger, ready.ID); got.Status != core.TrackReady || got.Version != 0 {
		t.Errorf("ready track = %+v, want it untouched", got)
	}

	ledger.FailWrites(nil)
	if err := ledger.Fail(ctx, core.TrackClaim{TrackID: pending.ID, UserID: pending.UserId, Number: core.NoClaim}, "x"); err != nil {
		t.Errorf("Fail after the store recovered = %v", err)
	}
}

func TestLedger_AnAudioRefIsInUseOnlyByAnotherTrack(t *testing.T) {
	track := readyTrack()
	ledger := memory.NewLedger(track, pendingTrack())
	ctx := t.Context()

	if inUse, err := ledger.AudioRefInUse(ctx, servingRef, ids.NewTrackId()); !inUse || err != nil {
		t.Errorf("AudioRefInUse by another = %v, %v, want true", inUse, err)
	}
	if inUse, _ := ledger.AudioRefInUse(ctx, servingRef, track.ID); inUse {
		t.Error("a track's own file counts as in use by another")
	}
	if inUse, _ := ledger.AudioRefInUse(ctx, freshRef, ids.NewTrackId()); inUse {
		t.Error("a file no track holds counts as in use")
	}
}

func TestLedger_FailDropsAFileThePendingTrackStillPointedAtAndNeedsAReason(t *testing.T) {
	track := pendingTrack()
	ref := servingRef
	track.AudioRef = &ref
	ledger := memory.NewLedger(track)

	if err := ledger.Fail(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, ""); err == nil {
		t.Fatal("Fail without a reason succeeded")
	}
	if got := committed(t, ledger, track.ID); got.Status != core.TrackPending || got.Version != 0 {
		t.Fatalf("track = %+v, want it untouched by a reasonless fail", got)
	}
	if err := ledger.Fail(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, "download_failed"); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	if got := committed(t, ledger, track.ID); got.AudioRef != nil {
		t.Errorf("audio ref = %q, want a failed track to hold no file", *got.AudioRef)
	}
}

func TestLedger_TheRejectedSourceKeysKeepTheNewestTwentyFive(t *testing.T) {
	track := pendingTrack()
	ledger := memory.NewLedger(track)
	var keys []core.SourceKey
	for i := range 26 {
		keys = append(keys, core.SourceKey(fmt.Sprintf("youtube:%02d", i)))
	}

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, RejectedSourceKeys: keys}))

	if got := committed(t, ledger, track.ID).RejectedSourceKeys; !slices.Equal(got, keys[1:]) {
		t.Errorf("rejected keys = %v, want the newest 25", got)
	}
}

func TestLedger_AKeyPushedOutOfTheRejectedSourceKeysCanBeRejectedAgainInTheSameCompletion(t *testing.T) {
	track := pendingTrack()
	for i := range 25 {
		track.RejectedSourceKeys = append(track.RejectedSourceKeys, core.SourceKey(fmt.Sprintf("youtube:%02d", i)))
	}
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, RejectedSourceKeys: []core.SourceKey{"youtube:new", "youtube:00"}}))

	want := append(slices.Clone(track.RejectedSourceKeys[2:]), "youtube:new", "youtube:00")
	if got := committed(t, ledger, track.ID).RejectedSourceKeys; !slices.Equal(got, want) {
		t.Errorf("rejected keys = %v, want %v", got, want)
	}
}

func TestLedger_ACompletionWithAConfidenceOutOfRangeOrBrokenEvidenceKeepsTheStoredOnes(t *testing.T) {
	cases := map[string]core.Completion{
		"above one":       {Confidence: 1.01, Evidence: json.RawMessage(`{"grade":"a"}`)},
		"below zero":      {Confidence: -0.01, Evidence: json.RawMessage(`{"grade":"a"}`)},
		"broken evidence": {Confidence: 0.9, Evidence: json.RawMessage(`{"grade":`)},
		"not a number":    {Confidence: math.NaN(), Evidence: json.RawMessage(`{"grade":"a"}`)},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			track := pendingTrack()
			track.Confidence, track.Evidence = 0.4, json.RawMessage(`{"grade":"b"}`)
			ledger := memory.NewLedger(track)
			c.AudioRef = servingRef

			requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), c))

			if got := committed(t, ledger, track.ID); got.Confidence != 0.4 || string(got.Evidence) != `{"grade":"b"}` {
				t.Errorf("confidence, evidence = %v, %s, want the stored ones kept", got.Confidence, got.Evidence)
			}
		})
	}
}

func TestLedger_ACompletionAtTheConfidenceBoundsOrWithEmptyEvidenceIsStored(t *testing.T) {
	for _, c := range []core.Completion{
		{Confidence: 0, Evidence: json.RawMessage(`{"grade":"f"}`)},
		{Confidence: 1, Evidence: json.RawMessage(`{"grade":"a"}`)},
		{Confidence: 0.5, Evidence: json.RawMessage{}},
	} {
		track := pendingTrack()
		track.Confidence, track.Evidence = 0.4, json.RawMessage(`{"grade":"b"}`)
		ledger := memory.NewLedger(track)
		c.AudioRef = servingRef

		requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), c))

		if got := committed(t, ledger, track.ID); got.Confidence != c.Confidence || string(got.Evidence) != string(c.Evidence) {
			t.Errorf("confidence, evidence = %v, %s, want %v, %s", got.Confidence, got.Evidence, c.Confidence, c.Evidence)
		}
	}
}

func TestLedger_ARelabelTrimsItsTitleAndFallsBackToItForTheAlbum(t *testing.T) {
	track := pendingTrack()
	ledger := memory.NewLedger(track)

	requireNoError(t, ledger.Complete(t.Context(), unclaimed(track), core.Completion{AudioRef: servingRef, Relabel: &core.TrackLabel{MBID: "m", Title: "  Blinding Lights  ", Album: "  "}}))

	if got := committed(t, ledger, track.ID); got.Title != "Blinding Lights" || got.Album != "Blinding Lights" {
		t.Errorf("title, album = %q, %q, want the trimmed title for both", got.Title, got.Album)
	}
}

func TestLedger_ARelabelWithoutATitleOrAnMBIDFailsTheCompletionAndWritesNothing(t *testing.T) {
	for _, label := range []core.TrackLabel{{MBID: "m", Title: "  "}, {Title: "Blinding Lights"}} {
		track := pendingTrack()
		ledger := memory.NewLedger(track)

		err := ledger.Complete(t.Context(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: servingRef, Relabel: &label})

		if err == nil {
			t.Errorf("Complete with relabel %+v succeeded", label)
		}
		if got := committed(t, ledger, track.ID); got.Status != core.TrackPending || got.Title != "Blinding Lights" || got.Version != 0 {
			t.Errorf("track = %+v, want nothing written", got)
		}
	}
}

func trackLength(t *testing.T, seconds float64) music.TrackLength {
	t.Helper()
	length, err := music.TrackLengthOf(seconds)
	if err != nil {
		t.Fatalf("TrackLengthOf(%v) = %v", seconds, err)
	}
	return length
}

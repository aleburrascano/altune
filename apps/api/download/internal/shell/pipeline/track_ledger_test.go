package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

type libraryHalf struct {
	*memory.Ledger
	accepts bool
}

func (l libraryHalf) EvidenceAccepted(core.Completion) bool { return l.accepts }

func (l libraryHalf) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion, alongside database.Step) error {
	if err := l.Ledger.Complete(ctx, claim, c); err != nil {
		return fmt.Errorf("complete: %w", err)
	}
	if err := alongside.Run(ctx, nil); err != nil {
		return fmt.Errorf("write alongside: %w", err)
	}
	return nil
}

type ledgerFixture struct {
	library  *memory.Ledger
	state    *memory.UpgradeState
	evidence *memory.AcquisitionEvidence
	ledger   *pipeline.TrackLedger
	id       ids.TrackId
	user     ids.UserId
}

func newLedgerFixture(t *testing.T, accepts bool, seed func(*core.TrackSnapshot)) ledgerFixture {
	t.Helper()
	user := ids.NewUserId(ids.Real())
	snapshot := core.TrackSnapshot{ID: ids.NewTrackId(), UserId: user, Title: "Title", Artist: "Artist", Status: core.TrackPending}
	if seed != nil {
		seed(&snapshot)
	}
	library := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: snapshot})
	state := memory.NewUpgradeState(downloadtest.FixedNow, snapshot.ID)
	evidence := memory.NewAcquisitionEvidence()
	ledger, err := pipeline.NewTrackLedger(libraryHalf{Ledger: library, accepts: accepts}, state, evidence)
	if err != nil {
		t.Fatal(err)
	}
	return ledgerFixture{library: library, state: state, evidence: evidence, ledger: ledger, id: snapshot.ID, user: user}
}

func (f ledgerFixture) storedEvidence(t *testing.T) core.AcquisitionEvidence {
	t.Helper()
	got, err := f.evidence.Evidence(t.Context(), f.id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestGetJoinsDownloadsOwnEvidenceAndUpgradeStateToTheLibraryHalf(t *testing.T) {
	f := newLedgerFixture(t, true, func(s *core.TrackSnapshot) {
		s.Evidence = core.StoredEvidence{Acquisition: core.AcquisitionEvidence{Grade: core.GradeB}, Upgrade: core.UpgradeProgress{Tries: 9}}
	})
	f.state.Seed(f.id, core.UpgradeStateSnapshot{Progress: core.UpgradeProgress{Tries: 2}, RejectedSourceKeys: []core.SourceKey{"bad"}})
	if err := f.evidence.Stage(f.id, core.AcquisitionEvidence{Grade: core.GradeC, SourceKbps: 96}).Run(t.Context(), nil); err != nil {
		t.Fatal(err)
	}

	snap, err := f.ledger.Get(t.Context(), f.id, f.user)
	if err != nil {
		t.Fatal(err)
	}

	if got := snap.Evidence; got.Acquisition.Grade != core.GradeC || got.Acquisition.SourceKbps != 96 || got.Upgrade.Tries != 2 {
		t.Errorf("evidence = %+v, want download's own grade C at 96 kbps and the state's tries, never the library half's", got)
	}
	if len(snap.RejectedSourceKeys) != 1 || snap.RejectedSourceKeys[0] != "bad" {
		t.Errorf("rejected keys = %v, want the state's", snap.RejectedSourceKeys)
	}
}

func TestGetReturnsTheTrackNotFoundOfTheLibraryHalfWithoutReadingTheState(t *testing.T) {
	f := newLedgerFixture(t, true, nil)
	f.state.FailWith(errors.New("state must not be read"))

	_, err := f.ledger.Get(t.Context(), f.id, ids.NewUserId(ids.Real()))

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Fatalf("Get = %v, want ErrTrackNotFound", err)
	}
}

func TestCompleteMarksPendingTrackReadyAndSettlesTheRejectedKeys(t *testing.T) {
	f := newLedgerFixture(t, true, nil)

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad-key"}})
	if err != nil {
		t.Fatal(err)
	}

	if len(f.state.Settled()) != 1 || len(f.state.Settled()[0].Keys) != 1 || f.state.Settled()[0].Keys[0] != "bad-key" || !f.state.Settled()[0].Reset {
		t.Fatalf("upgrade state settled = %+v, want the rejected key and a reset for the replaced evidence", f.state.Settled())
	}
	if got, _ := f.library.Track(f.id); got.Status != core.TrackReady {
		t.Errorf("status = %v, want ready", got.Status)
	}
}

func TestCompleteSettlesNothingWhenThereIsNoRejectionAndNoNewEvidence(t *testing.T) {
	f := newLedgerFixture(t, false, nil)

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim}, core.Completion{AudioRef: "ref-1"})

	if err != nil || len(f.state.Settled()) != 0 {
		t.Errorf("Complete = %v, settled = %+v, want success and no state write", err, f.state.Settled())
	}
}

func TestCompleteReturnsTheStateErrorAndLeavesTheTrackUntouchedSoTheSchedulerRetries(t *testing.T) {
	f := newLedgerFixture(t, true, nil)
	stateErr := errors.New("state unavailable")
	f.state.FailWith(stateErr)

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}})

	if !errors.Is(err, stateErr) {
		t.Fatalf("Complete = %v, want the state error", err)
	}
	if got, _ := f.library.Track(f.id); got.Status != core.TrackPending {
		t.Errorf("status = %v, want the track untouched because the library write never ran", got.Status)
	}
}

func TestCompleteThatFailsAfterTheStateWriteIsRetriedWithTheSameStateWrite(t *testing.T) {
	f := newLedgerFixture(t, true, nil)
	completion := core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}, Confidence: 0.5, Evidence: &core.AcquisitionEvidence{Grade: core.GradeA}}
	f.library.FailWrites(errors.New("library down"))

	if err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim}, completion); err == nil {
		t.Fatal("Complete = nil, want the library write error")
	}
	f.library.FailWrites(nil)
	if err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim}, completion); err != nil {
		t.Fatalf("retried Complete = %v", err)
	}

	if len(f.state.Settled()) != 2 || !reflect.DeepEqual(f.state.Settled()[0], f.state.Settled()[1]) {
		t.Errorf("settled = %+v, want the identical idempotent write twice", f.state.Settled())
	}
	if got, _ := f.library.Track(f.id); got.Status != core.TrackReady {
		t.Errorf("status = %v, want ready after the retry", got.Status)
	}
}

func TestCompleteHandsTheClaimNumberToTheStateWriteAndReturnsALostLease(t *testing.T) {
	f := newLedgerFixture(t, true, nil)
	f.state.FailWith(core.ErrLeaseLost)

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: 4}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}})

	if !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("Complete = %v, want ErrLeaseLost from the state write under an old claim", err)
	}
	if len(f.state.Settled()) != 1 || f.state.Settled()[0].ClaimNumber != 4 {
		t.Errorf("settled = %+v, want one write carrying claim 4", f.state.Settled())
	}
	if got, _ := f.library.Track(f.id); got.Status != core.TrackPending {
		t.Errorf("status = %v, want pending because the library write never ran", got.Status)
	}
}

func TestCompleteResetsTheUpgradeEvidenceOnlyWhenTheLibraryAcceptsTheNewEvidence(t *testing.T) {
	cases := []struct {
		name      string
		accepts   bool
		wantReset bool
	}{
		{"evidence the library accepts", true, true},
		{"evidence the library refuses", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newLedgerFixture(t, tc.accepts, nil)

			err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}})
			if err != nil {
				t.Fatal(err)
			}
			if len(f.state.Settled()) != 1 || f.state.Settled()[0].Reset != tc.wantReset {
				t.Errorf("settled = %+v, want one write with reset = %v", f.state.Settled(), tc.wantReset)
			}
		})
	}
}

func TestCompleteByAnotherOwnerWritesNoUpgradeState(t *testing.T) {
	f := newLedgerFixture(t, true, nil)

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: ids.NewUserId(ids.Real()), Number: 1}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}})

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Fatalf("Complete = %v, want ErrTrackNotFound", err)
	}
	if len(f.state.Settled()) != 0 {
		t.Errorf("settled = %+v, want no state write for another owner's track", f.state.Settled())
	}
}

func TestNewTrackLedgerRefusesAMissingLibraryHalfUpgradeStateOrEvidence(t *testing.T) {
	library := libraryHalf{Ledger: memory.NewLedger()}
	cases := map[string]func() (*pipeline.TrackLedger, error){
		"no library half": func() (*pipeline.TrackLedger, error) {
			return pipeline.NewTrackLedger(nil, memory.NewUpgradeState(downloadtest.FixedNow), memory.NewAcquisitionEvidence())
		},
		"no upgrade state": func() (*pipeline.TrackLedger, error) {
			return pipeline.NewTrackLedger(library, nil, memory.NewAcquisitionEvidence())
		},
		"no acquisition evidence": func() (*pipeline.TrackLedger, error) {
			return pipeline.NewTrackLedger(library, memory.NewUpgradeState(downloadtest.FixedNow), nil)
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			if ledger, err := build(); err == nil || ledger != nil {
				t.Errorf("NewTrackLedger = %v, %v, want a refusal", ledger, err)
			}
		})
	}
}

func TestTrackLedgerKeepsTheUpgradeStateOfAMemoryStateAcrossGetAndComplete(t *testing.T) {
	user := ids.NewUserId(ids.Real())
	id := ids.NewTrackId()
	library := libraryHalf{Ledger: memory.NewLedger(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{ID: id, UserId: user, Status: core.TrackPending}}), accepts: true}
	ledger, err := pipeline.NewTrackLedger(library, memory.NewUpgradeState(downloadtest.FixedNow, id), memory.NewAcquisitionEvidence())
	if err != nil {
		t.Fatal(err)
	}

	if err := ledger.Complete(t.Context(), core.TrackClaim{TrackID: id, UserID: user, Number: core.NoClaim}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}}); err != nil {
		t.Fatal(err)
	}
	snap, err := ledger.Get(t.Context(), id, user)
	if err != nil {
		t.Fatal(err)
	}

	if len(snap.RejectedSourceKeys) != 1 || snap.RejectedSourceKeys[0] != "bad" {
		t.Errorf("rejected keys = %v, want the settled key read back through the memory state", snap.RejectedSourceKeys)
	}
}

func TestCompleteOfATrackDeletedBeforeItsStateIsSettledIsNotFound(t *testing.T) {
	f := newLedgerFixture(t, true, nil)
	f.state.DeleteTrack(f.id)

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: 1}, core.Completion{AudioRef: "ref-1", RejectedSourceKeys: []core.SourceKey{"bad"}})

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Complete = %v, want ErrTrackNotFound, as when the track is gone a moment earlier or later", err)
	}
	if track, _ := f.library.Track(f.id); track.Status != core.TrackPending {
		t.Errorf("status = %v, want the library half untouched", track.Status)
	}
}

func TestCompleteStoresTheAcceptedEvidenceInDownloadsOwnStoreWithTheTrackWrite(t *testing.T) {
	cases := []struct {
		name    string
		accepts bool
		want    core.AcquisitionEvidence
	}{
		{"evidence the library accepts", true, core.AcquisitionEvidence{Grade: core.GradeA, Verdict: "hard"}},
		{"evidence the library refuses", false, core.AcquisitionEvidence{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newLedgerFixture(t, tc.accepts, nil)

			err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim},
				core.Completion{AudioRef: "ref-1", Confidence: 0.5, Evidence: &core.AcquisitionEvidence{Grade: core.GradeA, Verdict: "hard"}})
			if err != nil {
				t.Fatal(err)
			}

			if got := f.storedEvidence(t); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("stored evidence = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCompleteWhoseTrackWriteFailsStoresNoEvidence(t *testing.T) {
	f := newLedgerFixture(t, true, nil)
	f.library.FailWrites(errors.New("library down"))

	err := f.ledger.Complete(t.Context(), core.TrackClaim{TrackID: f.id, UserID: f.user, Number: core.NoClaim},
		core.Completion{AudioRef: "ref-1", Confidence: 0.5, Evidence: &core.AcquisitionEvidence{Grade: core.GradeA}})

	if err == nil {
		t.Fatal("Complete = nil, want the library write error")
	}
	if got := f.storedEvidence(t); !reflect.DeepEqual(got, core.AcquisitionEvidence{}) {
		t.Errorf("stored evidence = %+v after a failed track write, want none", got)
	}
}

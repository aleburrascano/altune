package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"encoding/json"
	"testing"
)

type knownTracks struct{ *memory.UpgradeState }

func (k knownTracks) AddTrack(*testing.T) ids.TrackId {
	id := ids.NewTrackId()
	k.UpgradeState.AddTrack(id)
	return id
}

func (k knownTracks) DeleteTrack(_ *testing.T, trackID ids.TrackId) {
	k.UpgradeState.DeleteTrack(trackID)
}

func (k knownTracks) SeedEvidence(_ *testing.T, trackID ids.TrackId, evidence json.RawMessage) {
	k.Seed(trackID, core.UpgradeStateSnapshot{Evidence: evidence})
}

func TestUpgradeState_KeepsTheUpgradeStateRepoContract(t *testing.T) {
	contracttest.UpgradeStateRepoContract(t, func(*testing.T) contracttest.UpgradeStateRepoUnderTest {
		return knownTracks{memory.NewUpgradeState(clock.Now)}
	})
}

func TestUpgradeState_SettleKeepsTheRejectedKeysAndResetsEvidenceOnlyWhenAsked(t *testing.T) {
	ctx := t.Context()
	id := ids.NewTrackId()
	state := memory.NewUpgradeState(clock.Now, id)

	if err := state.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"a"}, Evidence: core.KeepEvidence}); err != nil {
		t.Fatal(err)
	}
	if got, _ := state.State(ctx, id); len(got.RejectedSourceKeys) != 1 || got.Evidence != nil {
		t.Fatalf("State after a keep = %+v, want the key and no evidence", got)
	}
	if err := state.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"b"}, Evidence: core.ResetEvidence}); err != nil {
		t.Fatal(err)
	}

	got, _ := state.State(ctx, id)
	if len(got.RejectedSourceKeys) != 2 || string(got.Evidence) != "{}" {
		t.Errorf("State after a reset = %+v, want both keys and empty evidence", got)
	}
}

func TestUpgradeState_ACorruptTryCountPanicsInsteadOfCountingZero(t *testing.T) {
	state := memory.NewUpgradeState(clock.Now)
	id := ids.NewTrackId()
	state.Seed(id, core.UpgradeStateSnapshot{Evidence: json.RawMessage(`{"upgrade_tries":"many"}`)})

	timingtest.ExpectPanic(t, "NoteAttempt on a corrupt try count returned instead of failing loudly", func() {
		_, _ = state.NoteAttempt(t.Context(), id, core.UpgradeAttempt{CountsAsTry: true})
	})
}

func TestUpgradeState_AnUnknownTrackHasNoState(t *testing.T) {
	got, err := memory.NewUpgradeState(clock.Now).State(t.Context(), ids.NewTrackId())

	if err != nil || len(got.RejectedSourceKeys) != 0 || got.Evidence != nil {
		t.Errorf("State = %+v, %v, want empty", got, err)
	}
}

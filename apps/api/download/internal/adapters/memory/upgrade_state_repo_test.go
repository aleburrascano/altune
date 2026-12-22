package memory_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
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

func TestUpgradeState_KeepsTheUpgradeStateRepoContract(t *testing.T) {
	contracttest.UpgradeStateRepoContract(t, func(*testing.T) contracttest.UpgradeStateRepoUnderTest {
		return knownTracks{memory.NewUpgradeState(downloadtest.FixedNow)}
	})
}

func TestUpgradeState_SettleKeepsTheRejectedKeysAndResetsEvidenceOnlyWhenAsked(t *testing.T) {
	ctx := t.Context()
	id := ids.NewTrackId()
	state := memory.NewUpgradeState(downloadtest.FixedNow, id)

	if err := state.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"a"}, Evidence: core.KeepEvidence}); err != nil {
		t.Fatal(err)
	}
	if got, _ := state.State(ctx, id); len(got.RejectedSourceKeys) != 1 || got.Progress != (core.UpgradeProgress{}) {
		t.Fatalf("State after a keep = %+v, want the key and no progress", got)
	}
	if err := state.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"b"}, Evidence: core.ResetEvidence}); err != nil {
		t.Fatal(err)
	}

	got, _ := state.State(ctx, id)
	if len(got.RejectedSourceKeys) != 2 || got.Progress != (core.UpgradeProgress{}) {
		t.Errorf("State after a reset = %+v, want both keys and no progress", got)
	}
}

func TestUpgradeState_AnUnknownTrackHasNoState(t *testing.T) {
	got, err := memory.NewUpgradeState(downloadtest.FixedNow).State(t.Context(), ids.NewTrackId())

	if err != nil || len(got.RejectedSourceKeys) != 0 || got.Progress != (core.UpgradeProgress{}) {
		t.Errorf("State = %+v, %v, want empty", got, err)
	}
}

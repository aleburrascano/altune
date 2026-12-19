package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

type UpgradeStateRepoUnderTest interface {
	ports.UpgradeState
	ports.InPlaceState
	NoteAttempt(ctx context.Context, trackID ids.TrackId, attempt core.UpgradeAttempt) (int, error)
	GiveUp(ctx context.Context, trackID ids.TrackId, generation int, reason string) error
	AddTrack(t *testing.T) ids.TrackId
	SeedEvidence(t *testing.T, trackID ids.TrackId, evidence json.RawMessage)
}

func upgradeStateOf(t *testing.T, repo UpgradeStateRepoUnderTest, trackID ids.TrackId) core.UpgradeStateSnapshot {
	t.Helper()
	got, err := repo.State(context.Background(), trackID)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	return got
}

func settleUpgrade(t *testing.T, repo UpgradeStateRepoUnderTest, trackID ids.TrackId, keys []string, fate core.EvidenceFate) {
	t.Helper()
	if err := repo.SettleAcquisition(context.Background(), trackID, 0, core.UpgradeSettlement{RejectedSourceKeys: keys, Evidence: fate}); err != nil {
		t.Fatalf("SettleAcquisition: %v", err)
	}
}

func upgradeEvidenceKeys(t *testing.T, snapshot core.UpgradeStateSnapshot) map[string]json.RawMessage {
	t.Helper()
	keys := map[string]json.RawMessage{}
	if len(snapshot.Evidence) == 0 {
		return keys
	}
	if err := json.Unmarshal(snapshot.Evidence, &keys); err != nil {
		t.Fatalf("evidence %s is not a JSON object: %v", snapshot.Evidence, err)
	}
	return keys
}

func noteAttempt(t *testing.T, repo UpgradeStateRepoUnderTest, trackID ids.TrackId, attempt core.UpgradeAttempt) int {
	t.Helper()
	tries, err := repo.NoteAttempt(context.Background(), trackID, attempt)
	if err != nil {
		t.Fatalf("NoteAttempt %+v: %v", attempt, err)
	}
	return tries
}

func noteInPlaceError(t *testing.T, repo UpgradeStateRepoUnderTest, trackID ids.TrackId) int {
	t.Helper()
	errCount, err := repo.NoteInPlaceError(context.Background(), trackID)
	if err != nil {
		t.Fatalf("NoteInPlaceFailure: %v", err)
	}
	return errCount
}

func recordInPlaceState(t *testing.T, repo UpgradeStateRepoUnderTest, trackID ids.TrackId, generation int, basis string, bitErrorRate float64) {
	t.Helper()
	if err := repo.RecordInPlaceState(context.Background(), trackID, core.InPlaceRecord{Generation: generation, Basis: basis, BitErrorRate: bitErrorRate}); err != nil {
		t.Fatalf("RecordInPlaceState: %v", err)
	}
}

var upgradeStateRepoContractCases = []struct {
	name string
	run  func(t *testing.T, repo UpgradeStateRepoUnderTest)
}{
	{"a track nothing was settled for has no state", contractAnUnsettledTrackHasNoState},
	{"settling keeps the rejected source keys in order, without empties or repeats", contractSettlingKeepsRejectedKeysInOrderWithoutEmptiesOrRepeats},
	{"settling keeps only the newest rejected source keys", contractSettlingKeepsOnlyTheNewestRejectedKeys},
	{"settling with the evidence kept leaves the evidence alone", contractSettlingWithEvidenceKeptLeavesItAlone},
	{"settling with the evidence reset empties it and keeps the rejected keys", contractSettlingWithEvidenceResetEmptiesItAndKeepsRejectedKeys},
	{"an attempt that counts raises the tries and stamps when it was tried", contractAnAttemptThatCountsRaisesTheTries},
	{"an attempt remembers the rejected source once and ignores an empty one", contractAnAttemptRemembersTheRejectedSourceOnce},
	{"giving up writes the generation and the reason and resets the tries", contractGivingUpWritesGenerationAndReasonAndResetsTries},
	{"an in-place state keeps the generation, the basis and the bit error rate, and clears the failures", contractAnInPlaceStateKeepsItsFactsAndClearsErrors},
	{"an in-place state with no basis and no bit error rate leaves them out", contractAnInPlaceStateWithoutBasisLeavesItOut},
	{"in-place failures are counted and stamp when the track was tried", contractInPlaceErrorsAreCountedAndStamped},
	{"state belongs to its own track", contractUpgradeStateBelongsToItsOwnTrack},
}

func UpgradeStateRepoContract(t *testing.T, newRepo func(t *testing.T) UpgradeStateRepoUnderTest) {
	t.Helper()
	for _, c := range upgradeStateRepoContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newRepo(t)) })
	}
}

func contractAnUnsettledTrackHasNoState(t *testing.T, repo UpgradeStateRepoUnderTest) {
	got := upgradeStateOf(t, repo, repo.AddTrack(t))

	if len(got.RejectedSourceKeys) != 0 || len(upgradeEvidenceKeys(t, got)) != 0 {
		t.Errorf("State = %+v, want no rejected keys and no evidence", got)
	}
}

func contractSettlingKeepsRejectedKeysInOrderWithoutEmptiesOrRepeats(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)

	settleUpgrade(t, repo, trackID, []string{"yt:a", "", "yt:b", "yt:a"}, core.KeepEvidence)
	settleUpgrade(t, repo, trackID, []string{"yt:c", "yt:b"}, core.KeepEvidence)

	if got, want := upgradeStateOf(t, repo, trackID).RejectedSourceKeys, []string{"yt:a", "yt:b", "yt:c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RejectedSourceKeys = %v, want %v", got, want)
	}
}

func contractSettlingKeepsOnlyTheNewestRejectedKeys(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)
	var keys []string
	for i := range core.MaxRejectedSourceKeys + 5 {
		keys = append(keys, fmt.Sprintf("yt:%02d", i))
	}

	settleUpgrade(t, repo, trackID, keys, core.KeepEvidence)

	if got, want := upgradeStateOf(t, repo, trackID).RejectedSourceKeys, keys[5:]; !reflect.DeepEqual(got, want) {
		t.Errorf("RejectedSourceKeys = %v, want the newest %d: %v", got, core.MaxRejectedSourceKeys, want)
	}
}

func contractSettlingWithEvidenceKeptLeavesItAlone(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)
	repo.SeedEvidence(t, trackID, json.RawMessage(`{"upgrade_tries":2}`))

	settleUpgrade(t, repo, trackID, []string{"yt:a"}, core.KeepEvidence)

	if keys := upgradeEvidenceKeys(t, upgradeStateOf(t, repo, trackID)); string(keys["upgrade_tries"]) != "2" {
		t.Errorf("evidence = %v, want upgrade_tries kept at 2", keys)
	}
}

func contractSettlingWithEvidenceResetEmptiesItAndKeepsRejectedKeys(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)
	repo.SeedEvidence(t, trackID, json.RawMessage(`{"upgrade_tries":2}`))

	settleUpgrade(t, repo, trackID, []string{"yt:a"}, core.ResetEvidence)

	got := upgradeStateOf(t, repo, trackID)
	if len(upgradeEvidenceKeys(t, got)) != 0 || !reflect.DeepEqual(got.RejectedSourceKeys, []string{"yt:a"}) {
		t.Errorf("State = %+v, want no evidence and the rejected key kept", got)
	}
}

func contractAnAttemptThatCountsRaisesTheTries(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)

	first := noteAttempt(t, repo, trackID, core.UpgradeAttempt{CountsAsTry: true})
	uncounted := noteAttempt(t, repo, trackID, core.UpgradeAttempt{})
	second := noteAttempt(t, repo, trackID, core.UpgradeAttempt{CountsAsTry: true})

	if first != 1 || uncounted != 1 || second != 2 {
		t.Errorf("tries = %d, %d, %d, want 1, 1, 2: only an attempt that counts raises them", first, uncounted, second)
	}
	keys := upgradeEvidenceKeys(t, upgradeStateOf(t, repo, trackID))
	if string(keys["upgrade_tries"]) != "2" || len(keys["upgrade_tried_at"]) == 0 {
		t.Errorf("evidence = %v, want upgrade_tries 2 and an upgrade_tried_at", keys)
	}
}

func contractAnAttemptRemembersTheRejectedSourceOnce(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)

	for _, key := range []string{"yt:a", "", "yt:a", "yt:b"} {
		noteAttempt(t, repo, trackID, core.UpgradeAttempt{RejectedSourceKey: key})
	}

	if got, want := upgradeStateOf(t, repo, trackID).RejectedSourceKeys, []string{"yt:a", "yt:b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RejectedSourceKeys = %v, want %v", got, want)
	}
}

func contractGivingUpWritesGenerationAndReasonAndResetsTries(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)
	noteAttempt(t, repo, trackID, core.UpgradeAttempt{CountsAsTry: true})

	if err := repo.GiveUp(context.Background(), trackID, 3, "no source graded above D after 3 tries"); err != nil {
		t.Fatalf("GiveUp: %v", err)
	}

	keys := upgradeEvidenceKeys(t, upgradeStateOf(t, repo, trackID))
	if string(keys["best_available_generation"]) != "3" || string(keys["best_available_reason"]) != `"no source graded above D after 3 tries"` ||
		len(keys["best_available_at"]) == 0 || string(keys["upgrade_tries"]) != "0" {
		t.Errorf("evidence = %v, want the best-available generation, reason and time and no tries", keys)
	}
}

func contractAnInPlaceStateKeepsItsFactsAndClearsErrors(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)
	noteInPlaceError(t, repo, trackID)

	recordInPlaceState(t, repo, trackID, 2, "acoustid", 0.06)

	keys := upgradeEvidenceKeys(t, upgradeStateOf(t, repo, trackID))
	if string(keys["in_place_generation"]) != "2" || string(keys["in_place_basis"]) != `"acoustid"` ||
		string(keys["in_place_bit_error_rate"]) != "0.06" || len(keys["in_place_at"]) == 0 {
		t.Errorf("evidence = %v, want the in-place generation, basis, bit error rate and time", keys)
	}
	if _, failing := keys["in_place_failures"]; failing {
		t.Errorf("evidence = %v, want the in-place failures cleared", keys)
	}
}

func contractAnInPlaceStateWithoutBasisLeavesItOut(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)

	recordInPlaceState(t, repo, trackID, 2, "", 0)

	keys := upgradeEvidenceKeys(t, upgradeStateOf(t, repo, trackID))
	if _, ok := keys["in_place_basis"]; ok {
		t.Errorf("evidence = %v, want no in_place_basis", keys)
	}
	if _, ok := keys["in_place_bit_error_rate"]; ok {
		t.Errorf("evidence = %v, want no in_place_bit_error_rate", keys)
	}
}

func contractInPlaceErrorsAreCountedAndStamped(t *testing.T, repo UpgradeStateRepoUnderTest) {
	trackID := repo.AddTrack(t)

	first := noteInPlaceError(t, repo, trackID)
	second := noteInPlaceError(t, repo, trackID)

	if first != 1 || second != 2 {
		t.Errorf("failures = %d, %d, want 1, 2", first, second)
	}
	if keys := upgradeEvidenceKeys(t, upgradeStateOf(t, repo, trackID)); string(keys["in_place_failures"]) != "2" || len(keys["upgrade_tried_at"]) == 0 {
		t.Errorf("evidence = %v, want in_place_failures 2 and an upgrade_tried_at", keys)
	}
}

func contractUpgradeStateBelongsToItsOwnTrack(t *testing.T, repo UpgradeStateRepoUnderTest) {
	mine, other := repo.AddTrack(t), repo.AddTrack(t)

	settleUpgrade(t, repo, other, []string{"yt:a"}, core.KeepEvidence)

	if got := upgradeStateOf(t, repo, mine); len(got.RejectedSourceKeys) != 0 {
		t.Errorf("State for another track = %+v, want none", got)
	}
}

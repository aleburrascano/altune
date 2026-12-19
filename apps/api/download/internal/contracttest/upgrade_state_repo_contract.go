package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"encoding/json"
	"errors"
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
	DeleteTrack(t *testing.T, trackID ids.TrackId)
}

type upgradeTrack struct {
	repo UpgradeStateRepoUnderTest
	id   ids.TrackId
}

func newUpgradeTrack(t *testing.T, repo UpgradeStateRepoUnderTest) upgradeTrack {
	t.Helper()
	return upgradeTrack{repo: repo, id: repo.AddTrack(t)}
}

func (u upgradeTrack) state(t *testing.T) core.UpgradeStateSnapshot {
	t.Helper()
	got, err := u.repo.State(context.Background(), u.id)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	return got
}

func (u upgradeTrack) settle(t *testing.T, settlement core.UpgradeSettlement) {
	t.Helper()
	if err := u.repo.SettleAcquisition(context.Background(), u.id, core.NoClaim, settlement); err != nil {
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

func (u upgradeTrack) noteAttempt(t *testing.T, attempt core.UpgradeAttempt) int {
	t.Helper()
	tries, err := u.repo.NoteAttempt(context.Background(), u.id, attempt)
	if err != nil {
		t.Fatalf("NoteAttempt %+v: %v", attempt, err)
	}
	return tries
}

func (u upgradeTrack) noteInPlaceError(t *testing.T) int {
	t.Helper()
	errCount, err := u.repo.NoteInPlaceError(context.Background(), u.id)
	if err != nil {
		t.Fatalf("NoteInPlaceError: %v", err)
	}
	return errCount
}

func (u upgradeTrack) recordInPlaceState(t *testing.T, record core.InPlaceRecord) {
	t.Helper()
	if err := u.repo.RecordInPlaceState(context.Background(), u.id, record); err != nil {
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
	{"settling with no claim number is refused and keeps nothing", contractSettlingWithNoClaimNumberIsRefused},
	{"a write that answers is refused for a track that never existed, and keeps nothing", contractAWriteThatAnswersIsRefusedForATrackThatNeverExisted},
	{"a write that answers is refused for a deleted track, and its state is gone", contractAWriteThatAnswersIsRefusedForADeletedTrack},
	{"a write with no answer changes nothing for a track that never existed", contractAWriteWithNoAnswerChangesNothingForATrackThatNeverExisted},
	{"state belongs to its own track", contractUpgradeStateBelongsToItsOwnTrack},
}

func UpgradeStateRepoContract(t *testing.T, newRepo func(t *testing.T) UpgradeStateRepoUnderTest) {
	t.Helper()
	for _, c := range upgradeStateRepoContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newRepo(t)) })
	}
}

func contractAnUnsettledTrackHasNoState(t *testing.T, repo UpgradeStateRepoUnderTest) {
	got := newUpgradeTrack(t, repo).state(t)

	if len(got.RejectedSourceKeys) != 0 || len(upgradeEvidenceKeys(t, got)) != 0 {
		t.Errorf("State = %+v, want no rejected keys and no evidence", got)
	}
}

func contractSettlingKeepsRejectedKeysInOrderWithoutEmptiesOrRepeats(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	track.settle(t, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a", "", "yt:b", "yt:a"}, Evidence: core.KeepEvidence})
	track.settle(t, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:c", "yt:b"}, Evidence: core.KeepEvidence})

	if got, want := track.state(t).RejectedSourceKeys, []core.SourceKey{"yt:a", "yt:b", "yt:c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RejectedSourceKeys = %v, want %v", got, want)
	}
}

func contractSettlingKeepsOnlyTheNewestRejectedKeys(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	var keys []core.SourceKey
	for i := range core.MaxRejectedSourceKeys + 5 {
		keys = append(keys, core.SourceKey(fmt.Sprintf("yt:%02d", i)))
	}

	track.settle(t, core.UpgradeSettlement{RejectedSourceKeys: keys, Evidence: core.KeepEvidence})

	if got, want := track.state(t).RejectedSourceKeys, keys[5:]; !reflect.DeepEqual(got, want) {
		t.Errorf("RejectedSourceKeys = %v, want the newest %d: %v", got, core.MaxRejectedSourceKeys, want)
	}
}

func contractSettlingWithEvidenceKeptLeavesItAlone(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})

	track.settle(t, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a"}, Evidence: core.KeepEvidence})

	if keys := upgradeEvidenceKeys(t, track.state(t)); string(keys["upgrade_tries"]) != "2" {
		t.Errorf("evidence = %v, want upgrade_tries kept at 2", keys)
	}
}

func contractSettlingWithEvidenceResetEmptiesItAndKeepsRejectedKeys(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})

	track.settle(t, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a"}, Evidence: core.ResetEvidence})

	got := track.state(t)
	if len(upgradeEvidenceKeys(t, got)) != 0 || !reflect.DeepEqual(got.RejectedSourceKeys, []core.SourceKey{"yt:a"}) {
		t.Errorf("State = %+v, want no evidence and the rejected key kept", got)
	}
}

func contractAnAttemptThatCountsRaisesTheTries(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	first := track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})
	uncounted := track.noteAttempt(t, core.UpgradeAttempt{})
	second := track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})

	if first != 1 || uncounted != 1 || second != 2 {
		t.Errorf("tries = %d, %d, %d, want 1, 1, 2: only an attempt that counts raises them", first, uncounted, second)
	}
	keys := upgradeEvidenceKeys(t, track.state(t))
	if string(keys["upgrade_tries"]) != "2" || len(keys["upgrade_tried_at"]) == 0 {
		t.Errorf("evidence = %v, want upgrade_tries 2 and an upgrade_tried_at", keys)
	}
}

func contractAnAttemptRemembersTheRejectedSourceOnce(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	for _, key := range []core.SourceKey{"yt:a", "", "yt:a", "yt:b"} {
		track.noteAttempt(t, core.UpgradeAttempt{RejectedSourceKey: key})
	}

	if got, want := track.state(t).RejectedSourceKeys, []core.SourceKey{"yt:a", "yt:b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RejectedSourceKeys = %v, want %v", got, want)
	}
}

func contractGivingUpWritesGenerationAndReasonAndResetsTries(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})

	if err := repo.GiveUp(context.Background(), track.id, 3, "no source graded above D after 3 tries"); err != nil {
		t.Fatalf("GiveUp: %v", err)
	}

	keys := upgradeEvidenceKeys(t, track.state(t))
	if string(keys["best_available_generation"]) != "3" || string(keys["best_available_reason"]) != `"no source graded above D after 3 tries"` ||
		len(keys["best_available_at"]) == 0 || string(keys["upgrade_tries"]) != "0" {
		t.Errorf("evidence = %v, want the best-available generation, reason and time and no tries", keys)
	}
}

func contractAnInPlaceStateKeepsItsFactsAndClearsErrors(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteInPlaceError(t)

	track.recordInPlaceState(t, core.InPlaceRecord{Generation: 2, Basis: "acoustid", BitErrorRate: 0.06})

	keys := upgradeEvidenceKeys(t, track.state(t))
	if string(keys["in_place_generation"]) != "2" || string(keys["in_place_basis"]) != `"acoustid"` ||
		string(keys["in_place_bit_error_rate"]) != "0.06" || len(keys["in_place_at"]) == 0 {
		t.Errorf("evidence = %v, want the in-place generation, basis, bit error rate and time", keys)
	}
	if _, failing := keys["in_place_failures"]; failing {
		t.Errorf("evidence = %v, want the in-place failures cleared", keys)
	}
}

func contractAnInPlaceStateWithoutBasisLeavesItOut(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	track.recordInPlaceState(t, core.InPlaceRecord{Generation: 2})

	keys := upgradeEvidenceKeys(t, track.state(t))
	if _, ok := keys["in_place_basis"]; ok {
		t.Errorf("evidence = %v, want no in_place_basis", keys)
	}
	if _, ok := keys["in_place_bit_error_rate"]; ok {
		t.Errorf("evidence = %v, want no in_place_bit_error_rate", keys)
	}
}

func contractInPlaceErrorsAreCountedAndStamped(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	first := track.noteInPlaceError(t)
	second := track.noteInPlaceError(t)

	if first != 1 || second != 2 {
		t.Errorf("failures = %d, %d, want 1, 2", first, second)
	}
	if keys := upgradeEvidenceKeys(t, track.state(t)); string(keys["in_place_failures"]) != "2" || len(keys["upgrade_tried_at"]) == 0 {
		t.Errorf("evidence = %v, want in_place_failures 2 and an upgrade_tried_at", keys)
	}
}

func contractSettlingWithNoClaimNumberIsRefused(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	var forgotten core.ClaimNumber

	err := repo.SettleAcquisition(context.Background(), track.id, forgotten, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a"}, Evidence: core.KeepEvidence})

	if !errors.Is(err, core.ErrClaimNumberMissing) {
		t.Errorf("SettleAcquisition with the claim number forgotten = %v, want ErrClaimNumberMissing", err)
	}
	if keys := track.state(t).RejectedSourceKeys; len(keys) != 0 {
		t.Errorf("rejected keys = %v, want none kept", keys)
	}
}

func (u upgradeTrack) wantEveryAnsweringWriteRefused(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	_, attemptErr := u.repo.NoteAttempt(ctx, u.id, core.UpgradeAttempt{CountsAsTry: true, RejectedSourceKey: "yt:a"})
	_, inPlaceErr := u.repo.NoteInPlaceError(ctx, u.id)
	settleErr := u.repo.SettleAcquisition(ctx, u.id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a"}, Evidence: core.KeepEvidence})
	for write, err := range map[string]error{"NoteAttempt": attemptErr, "NoteInPlaceError": inPlaceErr, "SettleAcquisition": settleErr} {
		if !errors.Is(err, core.ErrTrackMissing) {
			t.Errorf("%s = %v, want ErrTrackMissing", write, err)
		}
	}
	u.wantNoState(t)
}

func (u upgradeTrack) wantNoState(t *testing.T) {
	t.Helper()
	if got := u.state(t); len(got.RejectedSourceKeys) != 0 || len(upgradeEvidenceKeys(t, got)) != 0 {
		t.Errorf("State = %+v, want none kept for a track that does not exist", got)
	}
}

func contractAWriteThatAnswersIsRefusedForATrackThatNeverExisted(t *testing.T, repo UpgradeStateRepoUnderTest) {
	upgradeTrack{repo: repo, id: contractIDs.NewTrackId()}.wantEveryAnsweringWriteRefused(t)
}

func contractAWriteThatAnswersIsRefusedForADeletedTrack(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true, RejectedSourceKey: "yt:a"})
	repo.DeleteTrack(t, track.id)

	track.wantEveryAnsweringWriteRefused(t)
}

func contractAWriteWithNoAnswerChangesNothingForATrackThatNeverExisted(t *testing.T, repo UpgradeStateRepoUnderTest) {
	unknown := upgradeTrack{repo: repo, id: contractIDs.NewTrackId()}

	if err := repo.GiveUp(context.Background(), unknown.id, 3, "nothing better"); err != nil {
		t.Errorf("GiveUp = %v, want nil", err)
	}
	unknown.recordInPlaceState(t, core.InPlaceRecord{Generation: 2, Basis: "acoustid"})

	unknown.wantNoState(t)
}

func contractUpgradeStateBelongsToItsOwnTrack(t *testing.T, repo UpgradeStateRepoUnderTest) {
	mine, other := newUpgradeTrack(t, repo), newUpgradeTrack(t, repo)

	other.settle(t, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a"}, Evidence: core.KeepEvidence})

	if got := mine.state(t); len(got.RejectedSourceKeys) != 0 {
		t.Errorf("State for another track = %+v, want none", got)
	}
}

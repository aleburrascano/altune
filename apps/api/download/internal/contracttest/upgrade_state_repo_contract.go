package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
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

	if len(got.RejectedSourceKeys) != 0 || got.Progress != (core.UpgradeProgress{}) {
		t.Errorf("State = %+v, want no rejected keys and no progress", got)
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

	if progress := track.state(t).Progress; progress.Tries != 2 {
		t.Errorf("progress = %+v, want the tries kept at 2", progress)
	}
}

func contractSettlingWithEvidenceResetEmptiesItAndKeepsRejectedKeys(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})
	track.noteAttempt(t, core.UpgradeAttempt{CountsAsTry: true})

	track.settle(t, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a"}, Evidence: core.ResetEvidence})

	got := track.state(t)
	if got.Progress != (core.UpgradeProgress{}) || !reflect.DeepEqual(got.RejectedSourceKeys, []core.SourceKey{"yt:a"}) {
		t.Errorf("State = %+v, want no progress and the rejected key kept", got)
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
	progress := track.state(t).Progress
	if progress.Tries != 2 || progress.TriedAt.IsZero() {
		t.Errorf("progress = %+v, want 2 tries and when it was tried", progress)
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

	progress := track.state(t).Progress
	if progress.BestAvailableGeneration != 3 || progress.BestAvailableReason != "no source graded above D after 3 tries" ||
		progress.BestAvailableAt.IsZero() || progress.Tries != 0 {
		t.Errorf("progress = %+v, want the best-available generation, reason and time and no tries", progress)
	}
}

func contractAnInPlaceStateKeepsItsFactsAndClearsErrors(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)
	track.noteInPlaceError(t)

	track.recordInPlaceState(t, core.InPlaceRecord{Generation: 2, Basis: "acoustid", BitErrorRate: 0.06})

	progress := track.state(t).Progress
	if progress.InPlaceGeneration != 2 || progress.InPlaceBasis != "acoustid" ||
		progress.InPlaceBitErrorRate != 0.06 || progress.InPlaceAt.IsZero() {
		t.Errorf("progress = %+v, want the in-place generation, basis, bit error rate and time", progress)
	}
	if progress.InPlaceFailures != 0 {
		t.Errorf("progress = %+v, want the in-place failures cleared", progress)
	}
}

func contractAnInPlaceStateWithoutBasisLeavesItOut(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	track.recordInPlaceState(t, core.InPlaceRecord{Generation: 2})

	if progress := track.state(t).Progress; progress.InPlaceBasis != "" || progress.InPlaceBitErrorRate != 0 {
		t.Errorf("progress = %+v, want no in-place basis and no bit error rate", progress)
	}
}

func contractInPlaceErrorsAreCountedAndStamped(t *testing.T, repo UpgradeStateRepoUnderTest) {
	track := newUpgradeTrack(t, repo)

	first := track.noteInPlaceError(t)
	second := track.noteInPlaceError(t)

	if first != 1 || second != 2 {
		t.Errorf("failures = %d, %d, want 1, 2", first, second)
	}
	if progress := track.state(t).Progress; progress.InPlaceFailures != 2 || progress.TriedAt.IsZero() {
		t.Errorf("progress = %+v, want 2 in-place failures and when it was tried", progress)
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
	if got := u.state(t); len(got.RejectedSourceKeys) != 0 || got.Progress != (core.UpgradeProgress{}) {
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

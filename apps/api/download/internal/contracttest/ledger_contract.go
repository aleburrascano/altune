package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"testing"
)

type LedgerUnderTest interface {
	ports.LibraryTracks
	AddTrack(t *testing.T, track core.TrackSnapshot)
}

const contractAudioRef core.AudioRef = "audio/contract.opus"

func contractTrack(status core.TrackStatus) core.TrackSnapshot {
	track := core.TrackSnapshot{
		ID: contractIDs.NewTrackId(), UserId: contractIDs.NewUserId(),
		Title: "Song", Artist: "Artist", Album: "Album", Status: status,
	}
	if status == core.TrackReady {
		track.Streamable = true
		return withFileOnRecord(track)
	}
	return withoutFileOnRecord(track)
}

func withFileOnRecord(track core.TrackSnapshot) core.TrackSnapshot {
	ref := contractAudioRef
	track.AudioRef = &ref
	return track
}

func withoutFileOnRecord(track core.TrackSnapshot) core.TrackSnapshot {
	track.AudioRef = nil
	return track
}

func added(t *testing.T, l LedgerUnderTest, status core.TrackStatus) core.TrackSnapshot {
	t.Helper()
	track := contractTrack(status)
	l.AddTrack(t, track)
	return track
}

func ownersView(t *testing.T, l LedgerUnderTest, track core.TrackSnapshot) core.TrackSnapshot {
	t.Helper()
	got, err := l.Get(context.Background(), track.ID, track.UserId)
	if err != nil || got == nil {
		t.Fatalf("Get as the owner = %+v, %v; want the track", got, err)
	}
	return *got
}

func someoneElse() ids.UserId { return contractIDs.NewUserId() }

func contractGetFindsATrackOnlyForItsOwner(t *testing.T, l LedgerUnderTest) {
	track := added(t, l, core.TrackPending)

	if got := ownersView(t, l, track); got.ID != track.ID || got.UserId != track.UserId {
		t.Errorf("Get as the owner = %+v, want track %v of user %v", got, track.ID, track.UserId)
	}
	if got, err := l.Get(context.Background(), track.ID, someoneElse()); got != nil || !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Get as another user = %+v, %v; want ErrTrackNotFound, exactly as for a missing track", got, err)
	}
	if got, err := l.Get(context.Background(), contractIDs.NewTrackId(), track.UserId); got != nil || !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Get of a missing track = %+v, %v; want ErrTrackNotFound", got, err)
	}
}

func wantUntouched(t *testing.T, l LedgerUnderTest, before core.TrackSnapshot) {
	t.Helper()
	after := ownersView(t, l, before)
	if after.Status != before.Status || after.Version != before.Version || after.AudioRef != nil {
		t.Errorf("track after the refused write = %+v, want it untouched: status %v, version %d, no audio", after, before.Status, before.Version)
	}
}

func contractCompleteOnAnotherOwnersTrackIsNotFoundAndWritesNothing(t *testing.T, l LedgerUnderTest) {
	track := added(t, l, core.TrackPending)
	before := ownersView(t, l, track)

	err := l.Complete(context.Background(), core.TrackClaim{TrackID: track.ID, UserID: someoneElse(), Number: core.NoClaim}, core.Completion{AudioRef: contractAudioRef})

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Complete as another user = %v, want ErrTrackNotFound", err)
	}
	wantUntouched(t, l, before)
}

func contractFailOnAnotherOwnersTrackIsNotFoundAndWritesNothing(t *testing.T, l LedgerUnderTest) {
	track := added(t, l, core.TrackPending)
	before := ownersView(t, l, track)

	err := l.Fail(context.Background(), core.TrackClaim{TrackID: track.ID, UserID: someoneElse(), Number: core.NoClaim}, "no_match_found")

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("Fail as another user = %v, want ErrTrackNotFound", err)
	}
	wantUntouched(t, l, before)
}

func contractAWriteToATrackThatNeverExistedIsNotFound(t *testing.T, l LedgerUnderTest) {
	ctx, unknown := context.Background(), contractTrack(core.TrackReady)
	claim := core.TrackClaim{TrackID: unknown.ID, UserID: unknown.UserId, Number: core.NoClaim}

	for write, err := range map[string]error{
		"Complete": l.Complete(ctx, claim, core.Completion{AudioRef: contractAudioRef}),
		"Fail":     l.Fail(ctx, claim, "no_match_found"),
		"RevertAt": l.RevertAt(ctx, unknown),
	} {
		if !errors.Is(err, core.ErrTrackNotFound) {
			t.Errorf("%s = %v, want ErrTrackNotFound", write, err)
		}
	}
	if err := l.Requeue(ctx, unknown.ID); err != nil {
		t.Errorf("Requeue = %v, want nil", err)
	}
}

func contractAWriteWithNoClaimNumberIsRefusedAndWritesNothing(t *testing.T, l LedgerUnderTest) {
	track := added(t, l, core.TrackPending)
	before := ownersView(t, l, track)
	forgotten := core.TrackClaim{TrackID: track.ID, UserID: track.UserId}

	completeErr := l.Complete(context.Background(), forgotten, core.Completion{AudioRef: contractAudioRef})
	failErr := l.Fail(context.Background(), forgotten, "no_match_found")

	if !errors.Is(completeErr, core.ErrClaimNumberMissing) || !errors.Is(failErr, core.ErrClaimNumberMissing) {
		t.Errorf("Complete and Fail with the claim number forgotten = %v, %v, want ErrClaimNumberMissing from both", completeErr, failErr)
	}
	wantUntouched(t, l, before)
}

func contractGetReportsEachStatusAndWhetherTheTrackIsStreamable(t *testing.T, l LedgerUnderTest) {
	for _, tt := range []struct {
		status     core.TrackStatus
		withFile   bool
		streamable bool
	}{
		{core.TrackPending, false, false},
		{core.TrackPending, true, false},
		{core.TrackReady, true, true},
		{core.TrackReady, false, false},
		{core.TrackFailed, false, false},
		{core.TrackFailed, true, false},
	} {
		track := withoutFileOnRecord(contractTrack(tt.status))
		if tt.withFile {
			track = withFileOnRecord(track)
		}
		track.Streamable = tt.streamable
		l.AddTrack(t, track)

		if got := ownersView(t, l, track); got.Status != tt.status || got.Streamable != tt.streamable {
			t.Errorf("a %v track with a file on record %v reads as %v, streamable %v; want %v, streamable %v", tt.status, tt.withFile, got.Status, got.Streamable, tt.status, tt.streamable)
		}
	}
}

type lengthUpdate struct{ stored, measured music.TrackLength }

func completeWithLength(t *testing.T, l LedgerUnderTest, lengths lengthUpdate) core.TrackSnapshot {
	t.Helper()
	track := contractTrack(core.TrackPending)
	track.StoredDuration = lengths.stored
	l.AddTrack(t, track)
	if err := l.Complete(context.Background(), core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: contractAudioRef, Duration: lengths.measured}); err != nil {
		t.Fatalf("Complete with length %v = %v, want the track marked ready", lengths.measured.Seconds(), err)
	}
	got := ownersView(t, l, track)
	if got.Status != core.TrackReady {
		t.Errorf("after completing with length %v the track is %v, want ready", lengths.measured.Seconds(), got.Status)
	}
	return got
}

func contractACompletionStoresAKnownLengthAndKeepsTheOldOneOverAnUnknownOne(t *testing.T, l LedgerUnderTest) {
	known, err := music.TrackLengthOf(201.5)
	if err != nil {
		t.Fatalf("TrackLengthOf(201.5) = %v", err)
	}
	if got := completeWithLength(t, l, lengthUpdate{measured: known}); got.StoredDuration != known {
		t.Errorf("after completing with 201.5 s the stored length is %v, want 201.5", got.StoredDuration.Seconds())
	}
	if got := completeWithLength(t, l, lengthUpdate{}); got.StoredDuration.Known() {
		t.Errorf("after completing with an unknown length the stored length is %v, want it left unknown", got.StoredDuration.Seconds())
	}
	prior := music.KnownTrackLength(180)
	if got := completeWithLength(t, l, lengthUpdate{stored: prior}); got.StoredDuration != prior {
		t.Errorf("after completing with an unknown length the stored length is %v, want the old %v kept", got.StoredDuration.Seconds(), prior.Seconds())
	}
}

var ledgerContractCases = []struct {
	name string
	run  func(t *testing.T, l LedgerUnderTest)
}{
	{"get finds a track only for its owner", contractGetFindsATrackOnlyForItsOwner},
	{"complete on another owner's track is not found and writes nothing", contractCompleteOnAnotherOwnersTrackIsNotFoundAndWritesNothing},
	{"fail on another owner's track is not found and writes nothing", contractFailOnAnotherOwnersTrackIsNotFoundAndWritesNothing},
	{"a write to a track that never existed is not found, and a requeue of it is no error", contractAWriteToATrackThatNeverExistedIsNotFound},
	{"a write with no claim number is refused and writes nothing", contractAWriteWithNoClaimNumberIsRefusedAndWritesNothing},
	{"get reports each status and whether the track is streamable", contractGetReportsEachStatusAndWhetherTheTrackIsStreamable},
	{"the status rules answer the same table for every status and event", contractTheStatusRulesAnswerTheSameTableForEveryStatusAndEvent},
	{"every write is legal exactly when the rules allow the event", contractEveryWriteIsLegalExactlyWhenTheRulesAllowTheEvent},
	{"a completion stores a known length and keeps the old one over an unknown one", contractACompletionStoresAKnownLengthAndKeepsTheOldOneOverAnUnknownOne},
}

func LedgerContract(t *testing.T, newLedger func(t *testing.T) LedgerUnderTest) {
	for _, c := range ledgerContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newLedger(t)) })
	}
}

func contractTheStatusRulesAnswerTheSameTableForEveryStatusAndEvent(t *testing.T, l LedgerUnderTest) {
	p, r, f := core.TrackPending, core.TrackReady, core.TrackFailed
	legal := map[core.TrackEvent]map[core.TrackStatus]core.TrackStatus{
		core.EventMarkReady:       {p: r, r: r, f: r},
		core.EventReplaceAudio:    {r: r},
		core.EventMarkFailed:      {p: f, r: f},
		core.EventFailPending:     {p: f},
		core.EventRevertToPending: {r: p, f: p},
	}
	for _, event := range core.TrackEvents() {
		for _, from := range core.TrackStatuses() {
			next, err := l.Next(from, event)
			want, ok := legal[event][from]
			switch {
			case !ok && !errors.Is(err, core.ErrIllegalTransition):
				t.Errorf("event %d from %s: err = %v, want an illegal transition", event, from, err)
			case ok && (err != nil || next != want):
				t.Errorf("event %d from %s: next = %s, %v; want %s", event, from, next, err, want)
			}
		}
	}
	for name, got := range map[string][]core.TrackStatus{"claimable": l.Claimable(), "retryable": l.Retryable(), "upgradable": l.Upgradable()} {
		want := map[string]core.TrackStatus{"claimable": p, "retryable": f, "upgradable": r}[name]
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s = %v, want [%s]", name, core.StatusWires(got), want)
		}
	}
}

type ledgerWrite struct {
	name  string
	event core.TrackEvent
	do    func(track core.TrackSnapshot) error
}

func (write ledgerWrite) checkFollowsTheRules(t *testing.T, l LedgerUnderTest, from core.TrackStatus) {
	t.Helper()
	track := added(t, l, from)
	snapshot := ownersView(t, l, track)

	err := write.do(snapshot)

	next, legal := l.Next(from, write.event)
	switch {
	case legal != nil:
		if !errors.Is(err, core.ErrIllegalTransition) {
			t.Errorf("%s from %s: err = %v, want an illegal transition", write.name, from, err)
		}
	case err != nil:
		t.Errorf("%s from %s: err = %v, want it applied", write.name, from, err)
	default:
		if got := ownersView(t, l, track); got.Status != next {
			t.Errorf("%s from %s: status = %s, want %s", write.name, from, got.Status, next)
		}
	}
}

func contractEveryWriteIsLegalExactlyWhenTheRulesAllowTheEvent(t *testing.T, l LedgerUnderTest) {
	ctx := context.Background()
	writes := []ledgerWrite{
		{"fail", core.EventFailPending, func(track core.TrackSnapshot) error {
			return l.Fail(ctx, core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, "no_match_found")
		}},
		{"revert", core.EventRevertToPending, func(track core.TrackSnapshot) error { return l.RevertAt(ctx, track) }},
		{"complete", core.EventMarkReady, func(track core.TrackSnapshot) error {
			return l.Complete(ctx, core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: contractAudioRef})
		}},
		{"replace", core.EventReplaceAudio, func(track core.TrackSnapshot) error {
			return l.Complete(ctx, core.TrackClaim{TrackID: track.ID, UserID: track.UserId, Number: core.NoClaim}, core.Completion{AudioRef: contractAudioRef + ".new", ReplaceAudio: true})
		}},
	}
	for _, write := range writes {
		for _, from := range core.TrackStatuses() {
			write.checkFollowsTheRules(t, l, from)
		}
	}
}

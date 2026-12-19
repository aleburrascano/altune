package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

type RejectionRepoUnderTest interface {
	ports.RejectionStore
	AddTrack(t *testing.T) ids.TrackId
}

var rejectionBasis = core.RejectionBasis{ExpectedSeconds: 204, ReferenceMBID: "11111111-2222-3333-4444-555555555555"}

func anHourAgo() time.Time { return clock.Now().Add(-time.Hour) }

func rejectionRecord(trackID ids.TrackId, key core.SourceKey, b core.RejectionBasis) core.CandidateRejectionRecord {
	return core.CandidateRejectionRecord{TrackID: trackID, SourceKey: key, Reason: "duration", Detail: "off", Basis: b}
}

func activeRejections(t *testing.T, repo RejectionRepoUnderTest, trackID ids.TrackId) []core.PriorRejection {
	t.Helper()
	got, err := repo.Active(context.Background(), trackID, anHourAgo())
	if err != nil {
		t.Fatalf("Active: %v", err)
	}
	return got
}

func recordRejections(t *testing.T, repo RejectionRepoUnderTest, records ...core.CandidateRejectionRecord) {
	t.Helper()
	if err := repo.Record(context.Background(), records); err != nil {
		t.Fatalf("Record: %v", err)
	}
}

var rejectionRepoContractCases = []struct {
	name string
	run  func(t *testing.T, repo RejectionRepoUnderTest)
}{
	{"a recorded rejection is active with the basis it was judged on", contractARecordedRejectionIsActiveWithItsBasis},
	{"active rejections belong to their own track", contractActiveRejectionsBelongToTheirOwnTrack},
	{"a rejection older than the asked window is not active", contractARejectionOlderThanTheWindowIsNotActive},
	{"rejecting a source again replaces what was recorded for it", contractRejectingASourceAgainReplacesIt},
	{"a batch naming one source twice keeps the last", contractABatchNamingOneSourceTwiceKeepsTheLast},
	{"active rejections come back in source key order", contractActiveRejectionsComeBackInSourceKeyOrder},
	{"a batch holding a rejection with no source key is refused whole", contractABatchHoldingARejectionWithNoSourceKeyIsRefusedWhole},
	{"a batch drops the rejections of a track that never existed and keeps the rest", contractABatchDropsTheRejectionsOfATrackThatNeverExisted},
	{"recording nothing is not an error", contractRecordingNothingIsNotAnError},
	{"a done context is refused", contractARejectionRepoRefusesADoneContext},
}

func RejectionRepoContract(t *testing.T, newRepo func(t *testing.T) RejectionRepoUnderTest) {
	t.Helper()
	for _, c := range rejectionRepoContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newRepo(t)) })
	}
}

func contractARecordedRejectionIsActiveWithItsBasis(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)
	basis := rejectionBasis

	recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", basis))

	want := []core.PriorRejection{{SourceKey: "yt:aaa", Basis: &basis}}
	if got := activeRejections(t, repo, trackID); !reflect.DeepEqual(got, want) {
		t.Errorf("Active = %+v, want %+v", got, want)
	}
}

func contractActiveRejectionsBelongToTheirOwnTrack(t *testing.T, repo RejectionRepoUnderTest) {
	mine, other := repo.AddTrack(t), repo.AddTrack(t)

	recordRejections(t, repo, rejectionRecord(other, "yt:aaa", rejectionBasis))

	if got := activeRejections(t, repo, mine); len(got) != 0 {
		t.Errorf("Active for another track = %+v, want none", got)
	}
}

func contractARejectionOlderThanTheWindowIsNotActive(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)
	recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", rejectionBasis))

	if got, err := repo.Active(context.Background(), trackID, clock.Now().Add(time.Hour)); err != nil || len(got) != 0 {
		t.Errorf("Active since an hour from now = %+v, %v, want none", got, err)
	}
}

func contractRejectingASourceAgainReplacesIt(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)
	later := core.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: "another"}

	for _, b := range []core.RejectionBasis{rejectionBasis, later} {
		recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", b))
	}

	want := []core.PriorRejection{{SourceKey: "yt:aaa", Basis: &later}}
	if got := activeRejections(t, repo, trackID); !reflect.DeepEqual(got, want) {
		t.Errorf("Active = %+v, want %+v", got, want)
	}
}

func contractABatchNamingOneSourceTwiceKeepsTheLast(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)
	last := core.RejectionBasis{ExpectedSeconds: 99, ReferenceMBID: "last"}

	recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", rejectionBasis), rejectionRecord(trackID, "yt:aaa", last))

	want := []core.PriorRejection{{SourceKey: "yt:aaa", Basis: &last}}
	if got := activeRejections(t, repo, trackID); !reflect.DeepEqual(got, want) {
		t.Errorf("Active = %+v, want %+v", got, want)
	}
}

func contractActiveRejectionsComeBackInSourceKeyOrder(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)

	recordRejections(t, repo, rejectionRecord(trackID, "yt:ccc", rejectionBasis), rejectionRecord(trackID, "yt:aaa", rejectionBasis), rejectionRecord(trackID, "yt:bbb", rejectionBasis))

	var keys []core.SourceKey
	for _, p := range activeRejections(t, repo, trackID) {
		keys = append(keys, p.SourceKey)
	}
	if want := []core.SourceKey{"yt:aaa", "yt:bbb", "yt:ccc"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
}

func contractABatchDropsTheRejectionsOfATrackThatNeverExisted(t *testing.T, repo RejectionRepoUnderTest) {
	unknown, kept := contractIDs.NewTrackId(), repo.AddTrack(t)

	recordRejections(t, repo,
		rejectionRecord(unknown, "yt:aaa", rejectionBasis),
		rejectionRecord(unknown, "", rejectionBasis),
		rejectionRecord(kept, "yt:aaa", rejectionBasis))

	if got := activeRejections(t, repo, unknown); len(got) != 0 {
		t.Errorf("Active for a track that never existed = %+v, want nothing", got)
	}
	if got := activeRejections(t, repo, kept); len(got) != 1 {
		t.Errorf("Active for the known track = %+v, want its one rejection", got)
	}
}

func contractRecordingNothingIsNotAnError(t *testing.T, repo RejectionRepoUnderTest) {
	if err := repo.Record(context.Background(), nil); err != nil {
		t.Errorf("Record(nil) = %v, want nil", err)
	}
}

func contractARejectionRepoRefusesADoneContext(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)
	done, cancel := context.WithCancel(context.Background())
	cancel()

	if err := repo.Record(done, []core.CandidateRejectionRecord{rejectionRecord(trackID, "yt:aaa", rejectionBasis)}); err == nil {
		t.Error("Record on a done context = nil, want an error")
	}
	if _, err := repo.Active(done, trackID, anHourAgo()); err == nil {
		t.Error("Active on a done context = nil, want an error")
	}
}

func contractABatchHoldingARejectionWithNoSourceKeyIsRefusedWhole(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := repo.AddTrack(t)

	err := repo.Record(context.Background(), []core.CandidateRejectionRecord{
		rejectionRecord(trackID, "yt:aaa", rejectionBasis), rejectionRecord(trackID, "", rejectionBasis),
	})

	if !errors.Is(err, core.ErrRowRefused) {
		t.Errorf("Record with an empty source key = %v, want ErrRowRefused", err)
	}
	if got := activeRejections(t, repo, trackID); len(got) != 0 {
		t.Errorf("Active = %+v, want nothing kept of the batch", got)
	}
}

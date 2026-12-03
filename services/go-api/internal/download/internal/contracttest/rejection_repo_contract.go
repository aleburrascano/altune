package contracttest

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"context"
	"reflect"
	"testing"
	"time"
)

type RejectionRepoUnderTest interface {
	ports.RejectionStore
}

var rejectionBasis = domain.RejectionBasis{ExpectedSeconds: 204, ReferenceMBID: "11111111-2222-3333-4444-555555555555"}

func anHourAgo() time.Time { return clock.Now().Add(-time.Hour) }

func rejectionRecord(trackID ids.TrackId, key string, b domain.RejectionBasis) domain.CandidateRejectionRecord {
	return domain.CandidateRejectionRecord{TrackID: domain.TrackID(trackID.String()), SourceKey: key, Reason: "duration", Detail: "off", Basis: b}
}

func activeRejections(t *testing.T, repo RejectionRepoUnderTest, trackID ids.TrackId, since time.Time) []domain.PriorRejection {
	t.Helper()
	got, err := repo.Active(context.Background(), trackID, since)
	if err != nil {
		t.Fatalf("Active: %v", err)
	}
	return got
}

func recordRejections(t *testing.T, repo RejectionRepoUnderTest, records ...domain.CandidateRejectionRecord) {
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
	trackID := ids.NewTrackId()
	basis := rejectionBasis

	recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", basis))

	want := []domain.PriorRejection{{SourceKey: "yt:aaa", Basis: &basis}}
	if got := activeRejections(t, repo, trackID, anHourAgo()); !reflect.DeepEqual(got, want) {
		t.Errorf("Active = %+v, want %+v", got, want)
	}
}

func contractActiveRejectionsBelongToTheirOwnTrack(t *testing.T, repo RejectionRepoUnderTest) {
	mine, other := ids.NewTrackId(), ids.NewTrackId()

	recordRejections(t, repo, rejectionRecord(other, "yt:aaa", rejectionBasis))

	if got := activeRejections(t, repo, mine, anHourAgo()); len(got) != 0 {
		t.Errorf("Active for another track = %+v, want none", got)
	}
}

func contractARejectionOlderThanTheWindowIsNotActive(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := ids.NewTrackId()
	recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", rejectionBasis))

	if got := activeRejections(t, repo, trackID, clock.Now().Add(time.Hour)); len(got) != 0 {
		t.Errorf("Active since an hour from now = %+v, want none", got)
	}
}

func contractRejectingASourceAgainReplacesIt(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := ids.NewTrackId()
	later := domain.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: "another"}

	for _, b := range []domain.RejectionBasis{rejectionBasis, later} {
		recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", b))
	}

	want := []domain.PriorRejection{{SourceKey: "yt:aaa", Basis: &later}}
	if got := activeRejections(t, repo, trackID, anHourAgo()); !reflect.DeepEqual(got, want) {
		t.Errorf("Active = %+v, want %+v", got, want)
	}
}

func contractABatchNamingOneSourceTwiceKeepsTheLast(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := ids.NewTrackId()
	last := domain.RejectionBasis{ExpectedSeconds: 99, ReferenceMBID: "last"}

	recordRejections(t, repo, rejectionRecord(trackID, "yt:aaa", rejectionBasis), rejectionRecord(trackID, "yt:aaa", last))

	want := []domain.PriorRejection{{SourceKey: "yt:aaa", Basis: &last}}
	if got := activeRejections(t, repo, trackID, anHourAgo()); !reflect.DeepEqual(got, want) {
		t.Errorf("Active = %+v, want %+v", got, want)
	}
}

func contractActiveRejectionsComeBackInSourceKeyOrder(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := ids.NewTrackId()

	recordRejections(t, repo, rejectionRecord(trackID, "yt:ccc", rejectionBasis), rejectionRecord(trackID, "yt:aaa", rejectionBasis), rejectionRecord(trackID, "yt:bbb", rejectionBasis))

	var keys []string
	for _, p := range activeRejections(t, repo, trackID, anHourAgo()) {
		keys = append(keys, p.SourceKey)
	}
	if want := []string{"yt:aaa", "yt:bbb", "yt:ccc"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
}

func contractRecordingNothingIsNotAnError(t *testing.T, repo RejectionRepoUnderTest) {
	if err := repo.Record(context.Background(), nil); err != nil {
		t.Errorf("Record(nil) = %v, want nil", err)
	}
}

func contractARejectionRepoRefusesADoneContext(t *testing.T, repo RejectionRepoUnderTest) {
	trackID := ids.NewTrackId()
	done, cancel := context.WithCancel(context.Background())
	cancel()

	if err := repo.Record(done, []domain.CandidateRejectionRecord{rejectionRecord(trackID, "yt:aaa", rejectionBasis)}); err == nil {
		t.Error("Record on a done context = nil, want an error")
	}
	if _, err := repo.Active(done, trackID, anHourAgo()); err == nil {
		t.Error("Active on a done context = nil, want an error")
	}
}

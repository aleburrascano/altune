package contracttest

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"context"
	"reflect"
	"testing"
)

type OutcomeRepoUnderTest interface {
	ports.OutcomeRecorder
	Recorded(t *testing.T, trackID domain.TrackID) []domain.AcquisitionOutcome
}

var outcomeRepoContractCases = []struct {
	name string
	run  func(t *testing.T, repo OutcomeRepoUnderTest)
}{
	{"an outcome reads back with every fact it was recorded with", contractAnOutcomeReadsBackWithEveryFact},
	{"an outcome with no optional facts reads back with them empty", contractAnOutcomeWithNoOptionalFactsReadsBackEmpty},
	{"outcomes of one track are all kept, in the order recorded", contractOutcomesOfOneTrackAreKeptInOrder},
	{"a done context is refused and leaves nothing recorded", contractAnOutcomeRepoRefusesADoneContext},
}

func OutcomeRepoContract(t *testing.T, newRepo func(t *testing.T) OutcomeRepoUnderTest) {
	t.Helper()
	for _, c := range outcomeRepoContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newRepo(t)) })
	}
}

func contractAnOutcomeReadsBackWithEveryFact(t *testing.T, repo OutcomeRepoUnderTest) {
	want := domain.AcquisitionOutcome{
		TrackID:         domain.TrackID(contractIDs.NewString()),
		Outcome:         domain.JobSucceeded,
		Reason:          "stored",
		ElapsedMs:       4200,
		StageMs:         map[string]int64{"search": 800, "download": 3000},
		SourceHost:      "www.youtube.com",
		Source:          domain.SourceFormat{ID: "251", Codec: "opus", Kbps: 130},
		Stored:          domain.StoredFile{Bytes: 5_000_000, Codec: "mp3"},
		Kind:            domain.JobKindReplace,
		Run:             2,
		Provenance:      "catalog",
		Confidence:      0.85,
		SourceKey:       "yt:abcdefghijk",
		TargetSeconds:   204,
		MeasuredSeconds: 203.5,
	}

	if err := repo.Record(context.Background(), want); err != nil {
		t.Fatalf("Record: %v", err)
	}

	got := repo.Recorded(t, want.TrackID)
	if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("Recorded = %+v, want exactly %+v", got, want)
	}
}

func contractAnOutcomeWithNoOptionalFactsReadsBackEmpty(t *testing.T, repo OutcomeRepoUnderTest) {
	want := domain.AcquisitionOutcome{
		TrackID:   domain.TrackID(contractIDs.NewString()),
		Outcome:   domain.JobFailed,
		Reason:    "no_match_found",
		ElapsedMs: 15,
		StageMs:   map[string]int64{},
	}

	if err := repo.Record(context.Background(), want); err != nil {
		t.Fatalf("Record: %v", err)
	}

	want.StageMs = nil
	got := repo.Recorded(t, want.TrackID)
	if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("Recorded = %+v, want exactly %+v (an empty stage map is stored as none)", got, want)
	}
}

func contractOutcomesOfOneTrackAreKeptInOrder(t *testing.T, repo OutcomeRepoUnderTest) {
	trackID := domain.TrackID(contractIDs.NewString())
	reasons := []string{"first", "second", "third"}

	for _, reason := range reasons {
		if err := repo.Record(context.Background(), domain.AcquisitionOutcome{TrackID: trackID, Outcome: domain.JobCancelled, Reason: reason}); err != nil {
			t.Fatalf("Record %s: %v", reason, err)
		}
	}

	var got []string
	for _, o := range repo.Recorded(t, trackID) {
		got = append(got, o.Reason)
	}
	if !reflect.DeepEqual(got, reasons) {
		t.Errorf("recorded reasons = %v, want %v", got, reasons)
	}
}

func contractAnOutcomeRepoRefusesADoneContext(t *testing.T, repo OutcomeRepoUnderTest) {
	done, cancel := context.WithCancel(context.Background())
	cancel()
	trackID := domain.TrackID(contractIDs.NewString())

	err := repo.Record(done, domain.AcquisitionOutcome{TrackID: trackID, Outcome: domain.JobSucceeded})

	if err == nil {
		t.Error("Record on a done context = nil, want an error")
	}
	if got := repo.Recorded(t, trackID); len(got) != 0 {
		t.Errorf("Recorded = %+v, want nothing", got)
	}
}

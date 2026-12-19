package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"reflect"
	"testing"
)

type OutcomeRepoUnderTest interface {
	ports.OutcomeRecorder
	Recorded(t *testing.T, trackID ids.TrackId) []core.AcquisitionOutcome
	AddTrack(t *testing.T) ids.TrackId
}

var outcomeRepoContractCases = []struct {
	name string
	run  func(t *testing.T, repo OutcomeRepoUnderTest)
}{
	{"an outcome reads back with every fact it was recorded with", contractAnOutcomeReadsBackWithEveryFact},
	{"an outcome with no optional facts reads back with them empty", contractAnOutcomeWithNoOptionalFactsReadsBackEmpty},
	{"outcomes of one track are all kept, in the order recorded", contractOutcomesOfOneTrackAreKeptInOrder},
	{"an outcome that breaks a rule of the store is refused and leaves nothing recorded", contractAnOutcomeThatBreaksARuleIsRefused},
	{"an outcome of a track that never existed is dropped without an error", contractAnOutcomeOfATrackThatNeverExistedIsDropped},
	{"a done context is refused and leaves nothing recorded", contractAnOutcomeRepoRefusesADoneContext},
}

func OutcomeRepoContract(t *testing.T, newRepo func(t *testing.T) OutcomeRepoUnderTest) {
	t.Helper()
	for _, c := range outcomeRepoContractCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newRepo(t)) })
	}
}

func contractAnOutcomeReadsBackWithEveryFact(t *testing.T, repo OutcomeRepoUnderTest) {
	want := core.AcquisitionOutcome{
		TrackID:         repo.AddTrack(t),
		Outcome:         core.JobSucceeded,
		Reason:          "stored",
		ElapsedMs:       4200,
		StageMs:         map[string]int64{"search": 800, "download": 3000},
		SourceHost:      "www.youtube.com",
		Source:          core.SourceFormat{ID: "251", Codec: "opus", Kbps: 130},
		Stored:          core.StoredFile{Bytes: 5_000_000, Codec: "mp3"},
		Kind:            core.JobKindReplace,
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
	want := core.AcquisitionOutcome{
		TrackID:   repo.AddTrack(t),
		Outcome:   core.JobFailed,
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
	trackID := repo.AddTrack(t)
	reasons := []string{"first", "second", "third"}

	for _, reason := range reasons {
		if err := repo.Record(context.Background(), core.AcquisitionOutcome{TrackID: trackID, Outcome: core.JobCancelled, Reason: reason}); err != nil {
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
	trackID := repo.AddTrack(t)

	err := repo.Record(done, core.AcquisitionOutcome{TrackID: trackID, Outcome: core.JobSucceeded})

	if err == nil {
		t.Error("Record on a done context = nil, want an error")
	}
	if got := repo.Recorded(t, trackID); len(got) != 0 {
		t.Errorf("Recorded = %+v, want nothing", got)
	}
}

func contractAnOutcomeOfATrackThatNeverExistedIsDropped(t *testing.T, repo OutcomeRepoUnderTest) {
	for name, elapsed := range map[string]int64{"a valid outcome": 15, "an outcome that breaks a rule": -1} {
		outcome := core.AcquisitionOutcome{TrackID: contractIDs.NewTrackId(), Outcome: core.JobFailed, ElapsedMs: elapsed}

		if err := repo.Record(context.Background(), outcome); err != nil {
			t.Errorf("Record of %s = %v, want nil", name, err)
		}
		if got := repo.Recorded(t, outcome.TrackID); len(got) != 0 {
			t.Errorf("Recorded after %s = %+v, want nothing", name, got)
		}
	}
}

func contractAnOutcomeThatBreaksARuleIsRefused(t *testing.T, repo OutcomeRepoUnderTest) {
	for name, spoil := range map[string]func(*core.AcquisitionOutcome){
		"a state that is not an outcome": func(o *core.AcquisitionOutcome) { o.Outcome = core.JobRunning },
		"a negative elapsed time":        func(o *core.AcquisitionOutcome) { o.ElapsedMs = -1 },
		"a negative source bitrate":      func(o *core.AcquisitionOutcome) { o.Source.Kbps = -1 },
		"a negative stored size":         func(o *core.AcquisitionOutcome) { o.Stored.Bytes = -1 },
		"a negative run":                 func(o *core.AcquisitionOutcome) { o.Run = -1 },
		"a negative target length":       func(o *core.AcquisitionOutcome) { o.TargetSeconds = -1 },
		"a negative measured length":     func(o *core.AcquisitionOutcome) { o.MeasuredSeconds = -1 },
	} {
		outcome := core.AcquisitionOutcome{TrackID: repo.AddTrack(t), Outcome: core.JobSucceeded}
		spoil(&outcome)

		if err := repo.Record(context.Background(), outcome); !errors.Is(err, core.ErrRowRefused) {
			t.Errorf("Record of %s = %v, want ErrRowRefused", name, err)
		}
		if got := repo.Recorded(t, outcome.TrackID); len(got) != 0 {
			t.Errorf("Recorded after %s = %+v, want nothing", name, got)
		}
	}
}

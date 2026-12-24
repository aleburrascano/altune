package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeVerdicts struct {
	recorded bool
	err      error
	calls    int
}

func (f *fakeVerdicts) LockCheckedFile(ids.TrackId, core.AudioRef) database.Step {
	return database.StepOf(func(context.Context, pgx.Tx) error {
		switch {
		case f.err != nil:
			return f.err
		case !f.recorded:
			return database.ErrRowChanged
		}
		return nil
	})
}

func (f *fakeVerdicts) MirrorInPlaceVerdict(ids.TrackId, core.InPlaceRecord, core.Grade) database.Step {
	return database.StepOf(func(context.Context, pgx.Tx) error {
		f.calls++
		return nil
	})
}

func newInPlaceRecorder(t *testing.T, verdicts ports.InPlaceVerdicts, state ports.InPlaceState) *pipeline.InPlaceRecorder {
	t.Helper()
	recorder, err := pipeline.NewInPlaceRecorder(verdicts, memory.NewAcquisitionEvidence(), state)
	if err != nil {
		t.Fatal(err)
	}
	return recorder
}

func TestInPlaceRecorder_AStateFailureAfterTheVerdictIsReturnedAndRetryRewritesTheSameVerdict(t *testing.T) {
	verdicts := &fakeVerdicts{recorded: true}
	state := memory.NewUpgradeState(downloadtest.FixedNow)
	state.FailWith(errors.New("state unavailable"))
	recorder := newInPlaceRecorder(t, verdicts, state)
	id := ids.NewTrackId()
	record := core.InPlaceRecord{AudioRef: "ref", Generation: 2, Verdict: "hard", Grade: "A"}

	recorded, err := recorder.RecordInPlace(t.Context(), id, record)
	if err == nil || recorded {
		t.Fatalf("RecordInPlace = %v, %v, want the state error and not recorded", recorded, err)
	}

	state.FailWith(nil)
	recorded, err = recorder.RecordInPlace(t.Context(), id, record)
	if err != nil || !recorded {
		t.Fatalf("retried RecordInPlace = %v, %v, want recorded", recorded, err)
	}
	if verdicts.calls != 2 || state.InPlaceStateWrites() != 2 {
		t.Errorf("verdict writes = %d, state writes = %d, want the idempotent pair twice", verdicts.calls, state.InPlaceStateWrites())
	}
}

func TestInPlaceRecorder_AVerdictOnAFileThatChangedWritesNoState(t *testing.T) {
	verdicts := &fakeVerdicts{recorded: false}
	state := memory.NewUpgradeState(downloadtest.FixedNow)

	recorded, err := newInPlaceRecorder(t, verdicts, state).RecordInPlace(t.Context(), ids.NewTrackId(), core.InPlaceRecord{AudioRef: "old"})

	if err != nil || recorded || state.InPlaceStateWrites() != 0 {
		t.Errorf("RecordInPlace = %v, %v, state writes = %d, want not recorded and no state write", recorded, err, state.InPlaceStateWrites())
	}
}

func TestInPlaceRecorder_AVerdictErrorWritesNoState(t *testing.T) {
	verdicts := &fakeVerdicts{err: errors.New("library down")}
	state := memory.NewUpgradeState(downloadtest.FixedNow)

	_, err := newInPlaceRecorder(t, verdicts, state).RecordInPlace(t.Context(), ids.NewTrackId(), core.InPlaceRecord{})

	if !errors.Is(err, verdicts.err) || state.InPlaceStateWrites() != 0 {
		t.Errorf("RecordInPlace = %v, state writes = %d, want the verdict error and no state write", err, state.InPlaceStateWrites())
	}
}

func TestNewInPlaceRecorderRefusesAMissingVerdictsEvidenceOrState(t *testing.T) {
	cases := map[string]func() (*pipeline.InPlaceRecorder, error){
		"no verdicts": func() (*pipeline.InPlaceRecorder, error) {
			return pipeline.NewInPlaceRecorder(nil, memory.NewAcquisitionEvidence(), memory.NewUpgradeState(downloadtest.FixedNow))
		},
		"no evidence": func() (*pipeline.InPlaceRecorder, error) {
			return pipeline.NewInPlaceRecorder(&fakeVerdicts{}, nil, memory.NewUpgradeState(downloadtest.FixedNow))
		},
		"no state": func() (*pipeline.InPlaceRecorder, error) {
			return pipeline.NewInPlaceRecorder(&fakeVerdicts{}, memory.NewAcquisitionEvidence(), nil)
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			if recorder, err := build(); err == nil || recorder != nil {
				t.Errorf("NewInPlaceRecorder = %v, %v, want a refusal", recorder, err)
			}
		})
	}
}

package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/shared/events"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"log/slog"
	"testing"
)

type resolverDeletingTheTrack struct {
	pinnedRecordingResolver
	golden itsOnlyLoveTrack
}

func (r resolverDeletingTheTrack) Resolve(ctx context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	r.golden.book.DeleteTrack(r.golden.trackId)
	return r.pinnedRecordingResolver.Resolve(ctx, q)
}

func TestATrackDeletedDuringARunThatThenFailsEndsItAsALostLeaseWithNoFailureEvent(t *testing.T) {
	runs := map[string]struct {
		storedSeconds float64
		execute       func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error
		failure       events.EventType
	}{
		"acquire": {0, (*downloadtest.AcquisitionServices).Execute, events.TypeTrackAcquisitionFailed},
		"replace": {292, (*downloadtest.AcquisitionServices).ExecuteReplace, events.TypeTrackReplaceFailed},
	}
	failures := map[string]struct {
		sources *itsOnlyLoveSources
		finder  *stubRerecordingFinder
	}{
		"no source has it":                  {&itsOnlyLoveSources{}, &stubRerecordingFinder{}},
		"the second pass fails to download": {&itsOnlyLoveSources{rerecordingBroken: true}, findsGoldenRerecording()},
		"the second pass fails to commit":   {&itsOnlyLoveSources{}, findsGoldenRerecording()},
	}
	for kind, run := range runs {
		for name, failure := range failures {
			t.Run(kind+"/"+name, func(t *testing.T) {
				logs, published := logging.CaptureText(t, slog.LevelInfo), downloadtest.NewRecordingPublisher()
				golden := seedItsOnlyLove(t, run.storedSeconds, nil)
				svc := golden.service(failure.sources, failure.finder, withServiceResolver(resolverDeletingTheTrack{golden: golden}), withServiceEvents(published))

				err := run.execute(svc, t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId})

				if !errors.Is(err, core.ErrLeaseLost) {
					t.Errorf("run = %v, want ErrLeaseLost: the claim went with the track", err)
				}
				if got := published.Count(run.failure); got != 0 {
					t.Errorf("published %d failure events, want none for a deleted track", got)
				}
				if unexpected := errorsBesidesTheStep(logs.String()); unexpected != "" {
					t.Errorf("logged %q, want no error but the step's own", unexpected)
				}
			})
		}
	}
}

func TestALeaseLostInTheSecondPassIsNotReportedAsTheOriginalsFailure(t *testing.T) {
	published := downloadtest.NewRecordingPublisher()
	golden := seedItsOnlyLove(t, 292, nil)
	svc := golden.service(&itsOnlyLoveSources{}, findsGoldenRerecording(), withServiceEvents(published))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{
		UserID: golden.userId, TrackID: golden.trackId,
		CommitCheck: func(context.Context) error { return core.ErrLeaseLost },
	})

	if !errors.Is(err, core.ErrLeaseLost) || published.Count(events.TypeTrackReplaceFailed) != 0 {
		t.Errorf("ExecuteReplace = %v with %d failure events, want ErrLeaseLost and none: another worker has the job", err, published.Count(events.TypeTrackReplaceFailed))
	}
}

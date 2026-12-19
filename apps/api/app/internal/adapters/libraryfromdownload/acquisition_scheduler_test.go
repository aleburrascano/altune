package libraryfromdownload_test

import (
	"altune/api/app/internal/adapters/libraryfromdownload"
	"altune/api/download"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
)

type answeringDownloads struct {
	outcome download.ScheduleOutcome
	err     error
	user    ids.UserId
	track   ids.TrackId
}

func (d *answeringDownloads) Schedule(_ context.Context, userId ids.UserId, trackId ids.TrackId) (download.ScheduleOutcome, error) {
	d.user, d.track = userId, trackId
	return d.outcome, d.err
}

func TestAcquisitionScheduler_AnAcceptedTrackIsScheduledForItsOwner(t *testing.T) {
	downloads := &answeringDownloads{outcome: download.ScheduleAccepted}
	user, track := ids.NewUserId(ids.Real()), ids.NewTrackId()

	if err := libraryfromdownload.NewAcquisitionScheduler(downloads).Schedule(t.Context(), user, track); err != nil {
		t.Errorf("Schedule = %v, want nil for an accepted track", err)
	}

	if downloads.user != user || downloads.track != track {
		t.Errorf("scheduled track %s of %s, want %s of %s", downloads.track, downloads.user, track, user)
	}
}

func TestAcquisitionScheduler_EachRefusalTellsLibraryWhyTheTrackIsNotScheduled(t *testing.T) {
	for outcome, why := range map[download.ScheduleOutcome]string{
		download.ScheduleJobInFlight:  "another acquisition for this track is already running, try again later",
		download.ScheduleShuttingDown: "acquisition is shutting down, try again later",
		download.SchedulePaused:       "acquisition is paused, try again later",
	} {
		track := ids.NewTrackId()

		err := libraryfromdownload.NewAcquisitionScheduler(&answeringDownloads{outcome: outcome}).Schedule(t.Context(), ids.NewUserId(ids.Real()), track)

		if want := "schedule the download of track " + track.String() + ": " + why; err == nil || err.Error() != want {
			t.Errorf("Schedule = %v, want %q", err, want)
		}
	}
}

func TestAcquisitionScheduler_AnOutageKeepsItsCause(t *testing.T) {
	outage := errors.New("queue unavailable")

	err := libraryfromdownload.NewAcquisitionScheduler(&answeringDownloads{err: outage}).Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId())

	if !errors.Is(err, outage) {
		t.Errorf("Schedule = %v, want the outage", err)
	}
}

func TestAcquisitionScheduler_ADeletedTrackLeavesLibraryNothingToReport(t *testing.T) {
	downloads := &answeringDownloads{outcome: download.ScheduleTrackMissing}

	if err := libraryfromdownload.NewAcquisitionScheduler(downloads).Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil {
		t.Errorf("Schedule of a deleted track = %v, want nil: library would otherwise try to mark the gone track failed", err)
	}
}

package service_test

import (
	"altune/api/download/downloadtest"
	"altune/api/shared/events"
	"slices"
	"testing"
)

func TestWire_TheStagesAJobPublishesAreTheOnesTheEventSchemaDeclaresInOrder(t *testing.T) {
	job := scheduleAndFinish(t, downloadtest.FreshAudioSource{})

	want := []events.AcquisitionStage{
		events.StageSearch, events.StageSelect, events.StageDownload,
		events.StageTag, events.StageStore, events.StageUpdateTrack,
	}
	got := make([]events.AcquisitionStage, len(job.stages))
	for i, stage := range job.stages {
		got[i] = events.AcquisitionStage(stage)
	}
	if !slices.Equal(got, want) {
		t.Errorf("a job published the stages %v, want %v: the client maps each to a phase, and the spec lists them in this order", got, want)
	}
}

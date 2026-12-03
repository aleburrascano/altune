package music_test

import (
	"altune/go-api/internal/shared/music"
	"errors"
	"testing"
)

func TestTransition_AnswersTheDocumentedTableForEveryStatusAndEvent(t *testing.T) {
	t.Parallel()

	p, r, f := music.AcquisitionPending, music.AcquisitionReady, music.AcquisitionFailed
	want := map[music.AcquisitionEvent]map[music.AcquisitionStatus]*music.AcquisitionStatus{
		music.EventMarkReady:       {p: &r, r: &r, f: &r},
		music.EventReplaceAudio:    {p: nil, r: &r, f: nil},
		music.EventMarkFailed:      {p: &f, r: &f, f: nil},
		music.EventFailPending:     {p: &f, r: nil, f: nil},
		music.EventRevertToPending: {p: nil, r: &p, f: &p},
	}
	if len(want) != len(music.AcquisitionEvents()) {
		t.Fatalf("table covers %d events, the vocabulary has %d", len(want), len(music.AcquisitionEvents()))
	}
	for _, event := range music.AcquisitionEvents() {
		for _, from := range music.AcquisitionStatuses() {
			next, err := music.Transition(from, event)
			legal := want[event][from]
			switch {
			case legal == nil && !errors.Is(err, music.ErrIllegalAcquisitionTransition):
				t.Errorf("%s from %s: want illegal, got next=%s err=%v", event, from, next, err)
			case legal == nil && next != from:
				t.Errorf("%s from %s: an illegal transition moved the status to %s", event, from, next)
			case legal != nil && (err != nil || next != *legal):
				t.Errorf("%s from %s: want %s, got next=%s err=%v", event, from, *legal, next, err)
			}
		}
	}
}

func TestStatusSets_OwnTheQueueVocabulary(t *testing.T) {
	t.Parallel()

	if got := music.ClaimableStatuses(); len(got) != 1 || got[0] != music.AcquisitionPending {
		t.Errorf("claimable = %v, want [pending]", got)
	}
	if got := music.RetryableStatuses(); len(got) != 1 || got[0] != music.AcquisitionFailed {
		t.Errorf("retryable = %v, want [failed]", got)
	}
	if got := music.UpgradableStatuses(); len(got) != 1 || got[0] != music.AcquisitionReady {
		t.Errorf("upgradable = %v, want [ready]", got)
	}
}

func TestParseAcquisitionStatus_RoundTripsEveryStatusAndRefusesTheRest(t *testing.T) {
	t.Parallel()

	for _, s := range music.AcquisitionStatuses() {
		got, err := music.ParseAcquisitionStatus(s.String())
		if err != nil || got != s {
			t.Errorf("ParseAcquisitionStatus(%q) = %v, %v, want %v", s.String(), got, err, s)
		}
	}
	if _, err := music.ParseAcquisitionStatus("queued"); err == nil {
		t.Error("ParseAcquisitionStatus accepted an unknown status")
	}
}

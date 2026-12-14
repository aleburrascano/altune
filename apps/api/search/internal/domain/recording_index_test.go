package domain_test

import (
	"altune/api/search/internal/domain"
	"testing"
)

func TestRecordingIndex_TwoISRCsOnOneRecordingAreTheSameSong(t *testing.T) {
	index := domain.RecordingIndex{}
	index.Add("USSM10800001", "rec-1")
	index.Add("ussm10800002", "rec-1")

	same, known := index.Between("USSM10800001", "USSM10800002")

	if !same || !known {
		t.Fatalf("Between = (%v, %v), want same and known", same, known)
	}
}

func TestRecordingIndex_ISRCsOnDisjointRecordingsAreKnownDifferent(t *testing.T) {
	index := domain.RecordingIndex{}
	index.Add("USSM10800001", "rec-1")
	index.Add("USSM10800002", "rec-2")

	same, known := index.Between("USSM10800001", "USSM10800002")

	if same || !known {
		t.Fatalf("Between = (%v, %v), want different and known", same, known)
	}
}

func TestRecordingIndex_AnISRCWithTwoRecordingsIsTheSameAsEitherOfThem(t *testing.T) {
	index := domain.RecordingIndex{}
	index.Add("USSM10800001", "rec-1")
	index.Add("USSM10800001", "rec-2")
	index.Add("USSM10800002", "rec-2")

	if same, known := index.Between("USSM10800001", "USSM10800002"); !same || !known {
		t.Fatalf("Between = (%v, %v), want same: they share rec-2", same, known)
	}
}

func TestRecordingIndex_AnISRCItDoesNotKnowDecidesNothing(t *testing.T) {
	index := domain.RecordingIndex{}
	index.Add("USSM10800001", "rec-1")
	index.Add("", "rec-9")
	index.Add("USSM10800003", "")

	if _, known := index.Between("USSM10800001", "USSM10800002"); known {
		t.Fatal("a pair with an unknown ISRC was decided")
	}
	if len(index) != 1 {
		t.Fatalf("index = %v, want only the one valid entry", index)
	}
}

package learning_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"testing"
	"time"
)

func servedRig(t *testing.T) (*refitRig, domain.ModelID) {
	t.Helper()
	r := newRefitRig(t, bothAgree)
	good := r.publishLive(domain.ModelKindVotes, r.spotifyFavouringVotes(time.Time{}))
	return r, good
}

func TestServedModel_TheLiveVersionIsServedWhenTheServerAcceptsIt(t *testing.T) {
	r, good := servedRig(t)

	got, err := learning.ServedModel(t.Context(), r.registry, serverAcceptance(), domain.ModelKindVotes)

	if err != nil || !got.Found || got.Version.ID != good || got.Note != "" {
		t.Errorf("served = %+v (err %v), want version %d with no note", got, err, good)
	}
}

func TestServedModel_ARefusedLiveVersionFallsBackToTheNewestOneThatPassesThenToEmbedded(t *testing.T) {
	r, good := servedRig(t)
	r.publishLive(domain.ModelKindVotes, []byte(`{"version":1}`))

	got, err := learning.ServedModel(t.Context(), r.registry, serverAcceptance(), domain.ModelKindVotes)
	if err != nil || !got.Found || got.Version.ID != good || got.Note == "" {
		t.Fatalf("served = %+v (err %v), want the older accepted version %d and a note", got, err, good)
	}

	empty := &memory.ModelRegistry{}
	if _, err := empty.Publish(t.Context(), domain.ModelKindVotes, []byte(`{"version":1}`), "h", "test", "bad"); err != nil {
		t.Fatal(err)
	}
	got, err = learning.ServedModel(t.Context(), empty, serverAcceptance(), domain.ModelKindVotes)
	if err != nil || !got.Embedded() || got.Note == "" {
		t.Errorf("served = %+v (err %v), want the embedded model with a note when no version passes", got, err)
	}
}

func TestServedModel_AKindWithNoPointerIsEmbeddedAndAPinIsReported(t *testing.T) {
	r, good := servedRig(t)
	if err := r.registry.Point(t.Context(), domain.ModelKindVotes, good, "by hand"); err != nil {
		t.Fatal(err)
	}

	pinned, err := learning.ServedModel(t.Context(), r.registry, serverAcceptance(), domain.ModelKindVotes)
	if err != nil || !pinned.Pinned {
		t.Errorf("served = %+v (err %v), want the pin reported", pinned, err)
	}
	none, err := learning.ServedModel(t.Context(), r.registry, serverAcceptance(), domain.ModelKindSameItem)
	if err != nil || !none.Embedded() || none.Pinned {
		t.Errorf("served = %+v (err %v), want the embedded model, unpinned", none, err)
	}
}

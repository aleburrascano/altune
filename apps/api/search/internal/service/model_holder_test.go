package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"altune/api/shared/timingtest"
	"testing"
)

func TestModelHolder_ServesWhatItWasBuiltWith(t *testing.T) {
	matcher, votes := memory.SyntheticMatcher(), memory.SyntheticVotes()

	got := service.NewModelHolder(matcher, votes).Current()

	if got.Matcher.Cutoff() != matcher.Cutoff() || !got.Votes.Ready() {
		t.Fatalf("Current = %+v, want the matcher and votes it was built with", got)
	}
}

func TestModelHolder_SwappingOneKindLeavesTheOtherAlone(t *testing.T) {
	matcher := memory.SyntheticMatcher()
	h := service.NewModelHolder(matcher, domain.Votes{})

	h.SwapVotes(memory.SyntheticVotes())
	h.SwapMatcher(matcher.WithCutoff(0.77))

	got := h.Current()
	if !got.Votes.Ready() || got.Matcher.Cutoff() != 0.77 {
		t.Fatalf("Current = ready votes %v, cutoff %v; want both swaps kept", got.Votes.Ready(), got.Matcher.Cutoff())
	}
}

func readModels(t *testing.T, h *service.ModelHolder, base domain.Matcher, reads, maxCutoff int) {
	t.Helper()
	for range reads {
		m := h.Current()
		if !m.Votes.Ready() {
			t.Error("a read saw votes that were not ready")
			return
		}
		if c := m.Matcher.Cutoff(); c != base.Cutoff() && (c < 1 || c > float64(maxCutoff)) {
			t.Errorf("a read saw cutoff %v, which no swap wrote", c)
			return
		}
	}
}

func TestModelHolder_ConcurrentReadsAndSwapsLoseNoSwap(t *testing.T) {
	const swaps = 200
	base := memory.SyntheticMatcher()
	h := service.NewModelHolder(base, memory.SyntheticVotes())
	group := timingtest.NewGroup(t)
	for range 4 {
		group.Go(t.Context(), func() { readModels(t, h, base, swaps, swaps) })
	}
	group.Go(t.Context(), func() {
		for i := 1; i <= swaps; i++ {
			h.SwapMatcher(base.WithCutoff(float64(i)))
		}
	})
	group.Go(t.Context(), func() {
		for range swaps {
			h.SwapVotes(memory.SyntheticVotes())
		}
	})
	group.Wait()

	if got := h.Current().Matcher.Cutoff(); got != swaps {
		t.Errorf("final cutoff = %v, want the last swap %d", got, swaps)
	}
	if !h.Current().Votes.Ready() {
		t.Error("the votes swap was lost")
	}
}

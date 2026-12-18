package pacing_test

import (
	"altune/api/platform/outbound/internal/adapters/pacing"
	"context"
	"testing"
)

func TestNeverRetried_HoldsForAStrictOrBackgroundRequestOnly(t *testing.T) {
	cases := map[string]struct {
		lane func(context.Context) context.Context
		want bool
	}{
		"live":               {func(ctx context.Context) context.Context { return ctx }, false},
		"strict":             {pacing.Strict, true},
		"background":         {pacing.Background, true},
		"patient background": {pacing.PatientBackground, true},
	}
	for name, c := range cases {
		if got := pacing.NeverRetried(c.lane(t.Context())); got != c.want {
			t.Errorf("%s: NeverRetried = %v, want %v", name, got, c.want)
		}
	}
}

func TestRefusals_ReportRunsEveryHookAddedUnderItsContextAndNoOther(t *testing.T) {
	ctx, refusals := pacing.TrackRefusals(t.Context())
	var ran []string
	pacing.OnRefusal(ctx, func() { ran = append(ran, "first") })
	pacing.OnRefusal(ctx, func() { ran = append(ran, "second") })
	pacing.OnRefusal(t.Context(), func() { ran = append(ran, "untracked") })

	refusals.Report()

	if len(ran) != 2 || ran[0] != "first" || ran[1] != "second" {
		t.Fatalf("hooks run = %v, want [first second]", ran)
	}
}

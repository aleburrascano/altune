package pipeline_test

import (
	"altune/api/shared/pipeline"
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestRun_RunsTheStepsInOrderPassingEachResultOn(t *testing.T) {
	parse := pipeline.Start("parse", func(_ context.Context, text string) (int, error) { return strconv.Atoi(text) })
	double := pipeline.ThenPure(parse, "double", func(n int) int { return n * 2 })
	chain := pipeline.ThenPure(double, "spell", func(n int) string { return strconv.Itoa(n) + "!" })

	got, err := chain.Run(t.Context(), "21")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got != "42!" {
		t.Errorf("Run = %q, want 42!", got)
	}
}

func TestRun_AStepErrorStopsTheChainAndNamesTheStep(t *testing.T) {
	refused := errors.New("refused")
	later := false
	ask := pipeline.Start("ask", func(context.Context, string) (string, error) { return "", refused })
	chain := pipeline.ThenPure(ask, "shout", func(s string) string { later = true; return strings.ToUpper(s) })

	_, err := chain.Run(t.Context(), "q")

	if !errors.Is(err, refused) || !strings.Contains(err.Error(), "ask") {
		t.Errorf("Run error = %v, want the step's error, naming the step ask", err)
	}
	if later {
		t.Error("the step after the failed one ran")
	}
}

func TestRun_ACancelledRequestRunsNoFurtherStep(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	later := false
	first := pipeline.Start("first", func(_ context.Context, s string) (string, error) { cancel(); return s, nil })
	chain := pipeline.ThenPure(first, "second", func(s string) string { later = true; return s })

	_, err := chain.Run(ctx, "q")

	if !errors.Is(err, context.Canceled) || later {
		t.Errorf("Run error = %v, second ran = %v; want context.Canceled and no second step", err, later)
	}
}

type requestKey struct{}

func TestThen_AStepGetsTheRequestsContextAndItsErrorNamesTheStep(t *testing.T) {
	ctx := context.WithValue(t.Context(), requestKey{}, "r1")
	refused := errors.New("refused")
	parse := pipeline.Start("parse", func(_ context.Context, text string) (int, error) { return strconv.Atoi(text) })
	tag := pipeline.Then(parse, "tag", func(ctx context.Context, n int) (string, error) {
		request, _ := ctx.Value(requestKey{}).(string)
		return request + ":" + strconv.Itoa(n), nil
	})
	fail := pipeline.Then(tag, "fail", func(context.Context, string) (string, error) { return "", refused })

	got, err := tag.Run(ctx, "7")
	_, failed := fail.Run(ctx, "7")

	if err != nil || got != "r1:7" {
		t.Errorf("Run = %q, %v; want r1:7", got, err)
	}
	if !errors.Is(failed, refused) || !strings.Contains(failed.Error(), "step fail") {
		t.Errorf("Run error = %v, want the step's error naming the step fail", failed)
	}
}

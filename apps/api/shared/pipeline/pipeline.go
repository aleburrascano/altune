package pipeline

import (
	"context"
	"errors"
	"fmt"
)

var errNoSteps = errors.New("the chain has no step: build it with pipeline.Start")

type Chain[In, Out any] struct {
	run func(context.Context, In) (Out, error)
}

func Start[In, Out any](name string, step func(context.Context, In) (Out, error)) Chain[In, Out] {
	return Chain[In, Out]{run: func(ctx context.Context, in In) (Out, error) { return runStep(ctx, name, step, in) }}
}

func Then[In, Mid, Out any](chain Chain[In, Mid], name string, step func(context.Context, Mid) (Out, error)) Chain[In, Out] {
	return Chain[In, Out]{run: func(ctx context.Context, in In) (Out, error) {
		mid, err := chain.Run(ctx, in)
		if err != nil {
			var none Out
			return none, err
		}
		return runStep(ctx, name, step, mid)
	}}
}

func ThenPure[In, Mid, Out any](chain Chain[In, Mid], name string, step func(Mid) Out) Chain[In, Out] {
	pure := func(_ context.Context, mid Mid) (Out, error) { return step(mid), nil }
	return Then(chain, name, pure)
}

func (c Chain[In, Out]) Run(ctx context.Context, in In) (Out, error) {
	if c.run == nil {
		var none Out
		return none, errNoSteps
	}
	return c.run(ctx, in)
}

func runStep[In, Out any](ctx context.Context, name string, step func(context.Context, In) (Out, error), in In) (Out, error) {
	var none Out
	if err := ctx.Err(); err != nil {
		return none, fmt.Errorf("before step %s: %w", name, err)
	}
	out, err := step(ctx, in)
	if err != nil {
		return none, fmt.Errorf("step %s: %w", name, err)
	}
	return out, nil
}

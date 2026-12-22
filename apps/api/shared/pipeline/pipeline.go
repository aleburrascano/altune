package pipeline

import (
	"context"
)

type Chain[In, Out any] struct{}

func Start[In, Out any](name string, step func(context.Context, In) (Out, error)) Chain[In, Out] {
	return Chain[In, Out]{}
}

func Then[In, Mid, Out any](chain Chain[In, Mid], name string, step func(context.Context, Mid) (Out, error)) Chain[In, Out] {
	return Chain[In, Out]{}
}

func ThenPure[In, Mid, Out any](chain Chain[In, Mid], name string, step func(Mid) Out) Chain[In, Out] {
	return Chain[In, Out]{}
}

func (c Chain[In, Out]) Run(ctx context.Context, in In) (Out, error) {
	var out Out
	return out, nil
}

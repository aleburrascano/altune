package nearmiss

import "context"

func Handler(work func(context.Context)) func(context.Context) {
	return func(ctx context.Context) {
		work(ctx)
	}
}

func Root(work func(context.Context)) func() {
	return func() {
		work(context.Background())
	}
}

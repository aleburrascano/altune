package probe

import "context"

func Handler(work func(context.Context)) func(context.Context) {
	return func(ctx context.Context) {
		work(context.Background())
	}
}

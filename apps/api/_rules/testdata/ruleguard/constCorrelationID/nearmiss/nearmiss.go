package nearmiss

import "context"

type key struct{}

func Bind(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key{}, id)
}

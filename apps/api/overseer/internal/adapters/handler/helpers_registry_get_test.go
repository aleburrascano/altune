package handler_test

import (
	"altune/api/overseer/internal/core"
)

func (f fixedRegistry) Get(id core.BucketID) (core.Bucket, bool) {
	for _, b := range f.buckets {
		if b.Meta().ID == id {
			return b, true
		}
	}
	return nil, false
}

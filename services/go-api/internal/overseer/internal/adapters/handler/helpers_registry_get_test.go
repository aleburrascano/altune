package handler_test

import (
	"altune/go-api/internal/overseer/internal/domain"
)

func (f fixedRegistry) Get(id domain.BucketID) (domain.Bucket, bool) {
	for _, b := range f.buckets {
		if b.Meta().ID == id {
			return b, true
		}
	}
	return nil, false
}

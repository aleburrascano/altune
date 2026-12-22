package handler

import (
	"altune/api/search/internal/core/find"
	"altune/api/shared/clock"
	"context"

	"github.com/go-chi/chi/v5"
)

type Finder interface {
	Find(ctx context.Context, query find.Query) (find.Slate, error)
}

type FindHandler struct{}

func NewFindHandler(finder Finder, limit RequestLimit, now clock.Func) (*FindHandler, error) {
	return &FindHandler{}, nil
}

func (h *FindHandler) Mount(r chi.Router) {
}

package itunes

import (
	"altune/api/search/internal/core/store"
	"context"
	"errors"
	"net/http"
)

var ErrStoreClientRequired = errors.New("itunes store credits: an HTTP client is required")

type StoreCredits struct {
	client *http.Client
}

func NewStoreCredits(client *http.Client) (*StoreCredits, error) {
	return &StoreCredits{client: client}, nil
}

func (c *StoreCredits) Copyright(ctx context.Context, barcode store.Barcode) (store.Copyright, error) {
	return store.Copyright{}, nil
}

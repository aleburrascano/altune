package monitoringfromsearch_test

import (
	"altune/go-api/internal/app/bridges/monitoringfromsearch"
	"context"
	"errors"
	"testing"
	"time"
)

type fakeAuthFailureStore struct {
	total uint64
	err   error
}

func (f fakeAuthFailureStore) AuthFailureTotal(context.Context, time.Time, time.Time) (uint64, error) {
	return f.total, f.err
}

func TestAuthFailures_PassesTheTotalAndItsFailureThrough(t *testing.T) {
	boom := errors.New("boom")

	got, err := monitoringfromsearch.NewAuthFailures(fakeAuthFailureStore{total: 7}).AuthFailureTotal(context.Background(), time.Time{}, time.Time{})
	if err != nil || got != 7 {
		t.Fatalf("AuthFailureTotal = (%d, %v), want (7, nil)", got, err)
	}
	if _, err := monitoringfromsearch.NewAuthFailures(fakeAuthFailureStore{err: boom}).AuthFailureTotal(context.Background(), time.Time{}, time.Time{}); !errors.Is(err, boom) {
		t.Fatalf("AuthFailureTotal error = %v, want the store's failure", err)
	}
}

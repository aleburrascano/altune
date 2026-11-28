package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"errors"
	"testing"
)

func TestNullEventSourceReportsBucketError(t *testing.T) {
	down := errors.New("bucket down")
	n := service.NewNullEventSource(down)
	if n.Status() != domain.StatusDown {
		t.Fatalf("status = %v, want down", n.Status())
	}
	if !errors.Is(n.LastError(), down) {
		t.Fatalf("LastError() = %v, want wrapping %v", n.LastError(), down)
	}
}

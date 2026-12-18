package domain_test

import (
	"altune/api/download/internal/domain"
	"errors"
	"fmt"
	"testing"
)

func TestKindOf_FindsTheKindThroughAWrap(t *testing.T) {
	kind, ok := domain.KindOf(fmt.Errorf("claim job: %w", domain.ErrLeaseLost))

	if !ok || kind != domain.KindConflict {
		t.Errorf("KindOf(wrapped ErrLeaseLost) = %v, %v, want conflict", kind, ok)
	}
}

func TestKindOf_AnErrorWithNoKindHasNone(t *testing.T) {
	if kind, ok := domain.KindOf(errors.New("disk on fire")); ok {
		t.Errorf("KindOf(plain error) = %v, true, want no kind", kind)
	}
}

func TestKindedError_EachSentinelMatchesOnlyItself(t *testing.T) {
	if errors.Is(domain.ErrRetryNotFailed, domain.ErrReacquireNotReady) {
		t.Error("ErrRetryNotFailed matches ErrReacquireNotReady, want each sentinel to match only itself")
	}
}

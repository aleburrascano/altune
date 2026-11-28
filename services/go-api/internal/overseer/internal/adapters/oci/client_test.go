package oci_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"errors"
	"fmt"
	"testing"
)

func TestSourceDownErrorNamesTheUsageAPIAndKeepsItsCause(t *testing.T) {
	cause := errors.New("dial refused")
	err := fmt.Errorf("read spend: %w", &domain.SpendSourceDownError{Err: cause})

	var down *domain.SpendSourceDownError
	if !errors.As(err, &down) || down.Error() != "oci: usage-api unavailable: dial refused" {
		t.Fatalf("source-down error = %v, want the usage-api prefix and its cause", err)
	}
	if !errors.Is(err, cause) {
		t.Error("source-down error does not unwrap to its cause")
	}
	if !domain.IsSpendSourceDown(err) {
		t.Error("IsSourceDown = false for a wrapped SourceDownError, want true")
	}
	if domain.IsSpendSourceDown(cause) {
		t.Error("IsSourceDown = true for a plain error, want false")
	}
}

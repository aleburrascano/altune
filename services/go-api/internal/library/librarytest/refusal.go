package librarytest

import (
	"errors"
	"strings"
	"testing"
)

func RefusedWithText(t testing.TB, err error, wantText string) bool {
	t.Helper()
	if wantText == "" {
		requireNoError(t, err)
		return false
	}
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", wantText)
	}
	if !strings.Contains(err.Error(), wantText) {
		t.Fatalf("error = %q, want it to contain %q", err.Error(), wantText)
	}
	return true
}

func RefusedWith(t testing.TB, err, want error) bool {
	t.Helper()
	if want == nil {
		requireNoError(t, err)
		return false
	}
	if err == nil {
		t.Fatalf("expected error %v, got nil", want)
	}
	if !errors.Is(err, want) && !strings.Contains(err.Error(), want.Error()) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	return true
}

func requireNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

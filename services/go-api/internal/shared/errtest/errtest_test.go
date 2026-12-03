package errtest_test

import (
	"altune/go-api/internal/shared/errtest"
	"errors"
	"testing"
)

func TestSurface_PassesNilThrough(t *testing.T) {
	if err := errtest.Surface(nil); err != nil {
		t.Fatalf("Surface(nil) = %v, want nil", err)
	}
}

func TestSurface_KeepsTheCauseReachable(t *testing.T) {
	cause := errors.New("boom")

	err := errtest.Surface(cause)

	if !errors.Is(err, cause) {
		t.Fatalf("Surface(%v) = %v, want it to wrap the cause", cause, err)
	}
}

func TestSurfaceValue_KeepsTheValueAndTheCause(t *testing.T) {
	cause := errors.New("boom")

	got, err := errtest.SurfaceValue(7, cause)

	if got != 7 || !errors.Is(err, cause) {
		t.Fatalf("SurfaceValue(7, %v) = (%d, %v), want the value and a wrapped cause", cause, got, err)
	}
}

func TestSurfaceValue_PassesNilThrough(t *testing.T) {
	got, err := errtest.SurfaceValue("ok", nil)

	if got != "ok" || err != nil {
		t.Fatalf("SurfaceValue(ok, nil) = (%q, %v), want (ok, nil)", got, err)
	}
}

func TestSurface_KeepsTheMessageUnchanged(t *testing.T) {
	cause := errors.New("boom")

	if got := errtest.Surface(cause).Error(); got != cause.Error() {
		t.Fatalf("Surface(%q).Error() = %q, want the message unchanged", cause, got)
	}
}

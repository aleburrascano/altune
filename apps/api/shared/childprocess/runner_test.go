package childprocess_test

import (
	"altune/api/shared/childprocess"
	"context"
	"fmt"
	"testing"
	"time"
)

func boundedContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestRunWithEnv_GivesTheChildExactlyTheEnvironmentItWasHanded(t *testing.T) {
	t.Setenv("CHILDPROCESS_INHERITED", "leaked")

	stdout, _, err := childprocess.RunWithEnv(boundedContext(t), []string{"CHILDPROCESS_GIVEN=yes"}, "sh", "-c", `printf '%s|%s' "$CHILDPROCESS_GIVEN" "$CHILDPROCESS_INHERITED"`)

	if err != nil || stdout != "yes|" {
		t.Fatalf("got %q err %v, want the given variable and none of the parent's", stdout, err)
	}
}

func TestRunWithTimeout_CapsCapturedOutput(t *testing.T) {
	over := childprocess.MaxCaptureBytes + 4096
	stdout, _, err := childprocess.RunWithTimeout(
		t.Context(), 30*time.Second,
		"sh", "-c", fmt.Sprintf("head -c %d /dev/zero", over),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stdout) > childprocess.MaxCaptureBytes {
		t.Fatalf("stdout not capped: got %d bytes, cap %d", len(stdout), childprocess.MaxCaptureBytes)
	}
}

func TestRunCapture_FlagsOutputPastTheCap(t *testing.T) {
	over := childprocess.MaxCaptureBytes + 4096
	stdout, _, truncated, err := childprocess.RunCapture(boundedContext(t), "sh", "-c", fmt.Sprintf("head -c %d /dev/zero", over))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !truncated {
		t.Fatal("truncated = false for output past the cap")
	}
	if len(stdout) != childprocess.MaxCaptureBytes {
		t.Fatalf("stdout length %d, want %d", len(stdout), childprocess.MaxCaptureBytes)
	}
}

func TestRunCapture_DoesNotFlagOutputUnderTheCap(t *testing.T) {
	_, _, truncated, err := childprocess.RunCapture(boundedContext(t), "sh", "-c", "echo hi")
	if err != nil || truncated {
		t.Fatalf("got truncated=%v err=%v, want false nil", truncated, err)
	}
}

func TestRun_StillReturnsCutOutputWithoutError(t *testing.T) {
	over := childprocess.MaxCaptureBytes + 4096
	stdout, _, err := childprocess.Run(boundedContext(t), "sh", "-c", fmt.Sprintf("head -c %d /dev/zero", over))
	if err != nil || len(stdout) != childprocess.MaxCaptureBytes {
		t.Fatalf("got len %d err %v, want %d nil", len(stdout), err, childprocess.MaxCaptureBytes)
	}
}

func TestRunCapture_DoesNotFlagStdoutOfExactlyTheCap(t *testing.T) {
	stdout, _, truncated, err := childprocess.RunCapture(boundedContext(t), "sh", "-c", fmt.Sprintf("head -c %d /dev/zero", childprocess.MaxCaptureBytes))
	if err != nil || truncated {
		t.Fatalf("got truncated=%v err=%v, want false nil", truncated, err)
	}
	if len(stdout) != childprocess.MaxCaptureBytes {
		t.Fatalf("stdout length %d, want %d", len(stdout), childprocess.MaxCaptureBytes)
	}
}

func TestRunCapture_DoesNotFlagStdoutWhenOnlyStderrOverflows(t *testing.T) {
	over := childprocess.MaxCaptureBytes + 4096
	stdout, stderr, truncated, err := childprocess.RunCapture(boundedContext(t), "sh", "-c", fmt.Sprintf("echo hi; head -c %d /dev/zero 1>&2", over))
	if err != nil || truncated {
		t.Fatalf("got truncated=%v err=%v, want false nil", truncated, err)
	}
	if stdout != "hi\n" || len(stderr) != childprocess.MaxCaptureBytes {
		t.Fatalf("got stdout %q stderr len %d, want %q and %d", stdout, len(stderr), "hi\n", childprocess.MaxCaptureBytes)
	}
}

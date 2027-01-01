package childprocess_test

import (
	"altune/api/shared/childprocess"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"strings"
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

func childEnvironment(t *testing.T) map[string]string {
	t.Helper()
	stdout, _, err := childprocess.Run(boundedContext(t), "env")
	if err != nil {
		t.Fatalf("env failed: %v", err)
	}
	vars := map[string]string{}
	for _, line := range strings.Split(stdout, "\n") {
		if name, value, ok := strings.Cut(line, "="); ok {
			vars[name] = value
		}
	}
	return vars
}

func TestRun_KeepsTheServersSecretsFromTheChild(t *testing.T) {
	t.Setenv("ACOUSTID_API_KEY", "made-up-acoustid-key")
	t.Setenv("DATABASE_URL", "postgres://made-up-user:made-up-password@made-up-host/made-up-db")
	t.Setenv("AUTH_JWKS_URL", "https://made-up.example/jwks")

	vars := childEnvironment(t)

	for _, name := range []string{"ACOUSTID_API_KEY", "DATABASE_URL", "AUTH_JWKS_URL"} {
		if _, leaked := vars[name]; leaked {
			t.Errorf("the child saw %q, want only the allowed variables", name)
		}
	}
}

func TestRun_PassesTheChildTheVariablesItsToolsNeed(t *testing.T) {
	want := map[string]string{
		"PATH":           "/usr/local/bin:/usr/bin:/bin",
		"HOME":           "/made-up/home",
		"TMPDIR":         "/made-up/tmp",
		"LANG":           "C.UTF-8",
		"LC_ALL":         "C.UTF-8",
		"LC_CTYPE":       "C.UTF-8",
		"XDG_CACHE_HOME": "/made-up/cache",
		"HTTP_PROXY":     "http://made-up-proxy:3128",
		"HTTPS_PROXY":    "http://made-up-proxy:3128",
		"NO_PROXY":       "localhost",
		"http_proxy":     "http://made-up-proxy:3128",
		"https_proxy":    "http://made-up-proxy:3128",
		"no_proxy":       "localhost",
		"ALL_PROXY":      "socks5://made-up-proxy:1080",
		"all_proxy":      "socks5://made-up-proxy:1080",
	}
	for name, value := range want {
		t.Setenv(name, value)
	}

	vars := childEnvironment(t)

	for name, value := range want {
		if vars[name] != value {
			t.Errorf("the child saw %s=%q, want %q", name, vars[name], value)
		}
	}
}

func TestRunWithEnv_GivesTheChildNothingWhenHandedNil(t *testing.T) {
	t.Setenv("CHILDPROCESS_INHERITED", "leaked")

	stdout, _, err := childprocess.RunWithEnv(boundedContext(t), nil, "/bin/sh", "-c", `printf '%s' "$CHILDPROCESS_INHERITED"`)

	if err != nil || stdout != "" {
		t.Fatalf("got %q err %v, want none of the parent's variables", stdout, err)
	}
}

func TestWithDefaultTimeout_BoundsAContextWithNoDeadline(t *testing.T) {
	ctx, cancel := childprocess.WithDefaultTimeout(t.Context())
	defer cancel()

	deadline, bounded := ctx.Deadline()

	if !bounded || deadline.Sub(clock.Now()) > childprocess.DefaultTimeout {
		t.Fatalf("deadline = %v bounded = %v, want one within %v", deadline, bounded, childprocess.DefaultTimeout)
	}
}

func TestWithDefaultTimeout_KeepsAnEarlierDeadline(t *testing.T) {
	parent, cancelParent := context.WithTimeout(t.Context(), time.Minute)
	defer cancelParent()
	want, _ := parent.Deadline()

	ctx, cancel := childprocess.WithDefaultTimeout(parent)
	defer cancel()

	if got, _ := ctx.Deadline(); !got.Equal(want) {
		t.Fatalf("deadline = %v, want the caller's %v", got, want)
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

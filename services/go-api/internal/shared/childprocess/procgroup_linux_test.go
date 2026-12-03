package childprocess_test

import (
	"altune/go-api/internal/shared/childprocess"
	"altune/go-api/internal/shared/timingtest"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func grandchildScript(pidFile, tail string) string {
	return fmt.Sprintf(`sleep 300 & echo $! > %q; %s`, pidFile, tail)
}

func readPID(t *testing.T, pidFile string) int {
	t.Helper()
	var pid int
	timingtest.Until(t, 5*time.Second, "the grandchild PID to be written to "+pidFile, func() bool {
		b, err := os.ReadFile(pidFile)
		if err != nil {
			return false
		}
		parsed, convErr := strconv.Atoi(strings.TrimSpace(string(b)))
		if convErr != nil || parsed <= 0 {
			return false
		}
		pid = parsed
		return true
	})
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

func processAlive(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return syscall.Kill(pid, 0) == nil
	}
	if i := strings.LastIndexByte(string(stat), ')'); i >= 0 && i+2 < len(stat) {
		return stat[i+2] != 'Z'
	}
	return true
}

func assertGone(t *testing.T, pid int) {
	t.Helper()
	timingtest.Until(t, 3*time.Second, fmt.Sprintf("grandchild PID %d to be gone after the runner returned", pid), func() bool {
		return !processAlive(pid)
	})
}

func runAsync(t *testing.T, timeout time.Duration, script string) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, _, err := childprocess.RunWithTimeout(t.Context(), timeout, "sh", "-c", script)
		done <- err
	}()
	return done
}

func awaitBounded(t *testing.T, done <-chan error, limit time.Duration) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-timingtest.After(limit):
		t.Fatalf("RunWithTimeout did not return within %s", limit)
		return nil
	}
}

func TestRunWithTimeout_TimeoutKillsGrandchildPID(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "grandchild.pid")

	done := runAsync(t, 500*time.Millisecond, grandchildScript(pidFile, "wait"))
	pid := readPID(t, pidFile)
	if err := awaitBounded(t, done, 10*time.Second); err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
	assertGone(t, pid)
}

func TestRunWithTimeout_ChildExitReapsOrphanedGrandchild(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "grandchild.pid")

	done := runAsync(t, time.Minute, grandchildScript(pidFile, "exit 0"))
	pid := readPID(t, pidFile)
	if err := awaitBounded(t, done, 10*time.Second); err == nil {
		t.Fatal("expected an error for output left open by an orphaned grandchild, got nil")
	}
	assertGone(t, pid)
}

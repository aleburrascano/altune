package pipeline_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/errtest"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

const maxLiveTempAge = pipeline.AcquireTimeout + 15*time.Minute

type recordingWorkspace struct {
	cutoffs []time.Time
}

func (r *recordingWorkspace) Create(string) (string, error) { return "", nil }
func (r *recordingWorkspace) Remove(string) error           { return nil }
func (r *recordingWorkspace) Size(string) (int64, error)    { return 0, nil }
func (r *recordingWorkspace) SweepAbandoned(_ context.Context, abandonedBefore time.Time) int {
	r.cutoffs = append(r.cutoffs, abandonedBefore)
	return 0
}

func TestSweepStaleTempDirsSweepsOnceAndSparesEveryJobStillInsideAcquireTimeout(t *testing.T) {
	fake := &recordingWorkspace{}

	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	pipeline.SweepStaleTempDirs(t.Context(), fake, func() time.Time { return now })

	if len(fake.cutoffs) != 1 {
		t.Fatalf("SweepAbandoned calls = %d, want 1", len(fake.cutoffs))
	}
	if want := now.Add(-maxLiveTempAge); !fake.cutoffs[0].Equal(want) {
		t.Errorf("cutoff = %v, want %v, a margin past AcquireTimeout", fake.cutoffs[0], want)
	}
}

type osWorkspace struct{}

func (osWorkspace) Create(pattern string) (string, error) {
	dir, err := os.MkdirTemp("", core.TempDirPrefix+pattern)
	return dir, errtest.Surface(err)
}

func (osWorkspace) Remove(path string) error { return errtest.Surface(os.RemoveAll(path)) }

func (osWorkspace) Size(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, errtest.Surface(err)
	}
	return info.Size(), nil
}

func (osWorkspace) SweepAbandoned(context.Context, time.Time) int { return 0 }

type callRecordingWorkspace struct {
	inner ports.ScratchFolder

	mu      sync.Mutex
	removed []string
}

func newCallRecordingWorkspace() *callRecordingWorkspace {
	return &callRecordingWorkspace{inner: osWorkspace{}}
}

func (r *callRecordingWorkspace) Create(pattern string) (string, error) {
	return r.inner.Create(pattern)
}

func (r *callRecordingWorkspace) Remove(path string) error {
	r.mu.Lock()
	r.removed = append(r.removed, path)
	r.mu.Unlock()
	return r.inner.Remove(path)
}

func (r *callRecordingWorkspace) SweepAbandoned(ctx context.Context, t time.Time) int {
	return r.inner.SweepAbandoned(ctx, t)
}

func (r *callRecordingWorkspace) Size(path string) (int64, error) { return r.inner.Size(path) }

func (r *callRecordingWorkspace) removedPaths() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.removed...)
}

func TestCleanupTemp_RemovesTheWholeTempRootAndKeepsTheFolderAboveIt(t *testing.T) {
	above := t.TempDir()
	root := filepath.Join(above, "altune-acquire-x")
	nested := filepath.Join(root, "Artist", "Album")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(nested, "track.flac")
	if err := writeFixture(file, []byte("x")); err != nil {
		t.Fatal(err)
	}

	pipeline.CleanupTemp(t.Context(), osWorkspace{}, &pipeline.AcquisitionContext{TempPath: file, TempDir: root})

	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("temp root %q should be removed entirely, stat err = %v", root, err)
	}
	if _, err := os.Stat(above); err != nil {
		t.Errorf("the folder above the temp root must survive: %v", err)
	}
}

func TestCleanupTemp_WithoutTempDirKeepsTheFilesDirectoryAndTheOneAboveIt(t *testing.T) {
	outer := t.TempDir()
	parent := filepath.Join(outer, "sub")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(parent, "track.mp3")
	if err := writeFixture(file, []byte("x")); err != nil {
		t.Fatal(err)
	}

	pipeline.CleanupTemp(t.Context(), osWorkspace{}, &pipeline.AcquisitionContext{TempPath: file})

	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("temp file %q should be removed, stat err = %v", file, err)
	}
	if _, err := os.Stat(parent); err != nil {
		t.Errorf("the file's directory must survive: %v", err)
	}
	if _, err := os.Stat(outer); err != nil {
		t.Errorf("directory above the parent must survive: %v", err)
	}
}

func TestCleanupTemp_EmptyTempPathRemovesNothing(t *testing.T) {
	ws := newCallRecordingWorkspace()

	pipeline.CleanupTemp(t.Context(), ws, &pipeline.AcquisitionContext{TempDir: t.TempDir()})
	pipeline.CleanupTemp(t.Context(), ws, &pipeline.AcquisitionContext{})

	if got := ws.removedPaths(); len(got) != 0 {
		t.Errorf("Remove calls = %v, want 0", got)
	}
}

type failingRemoveWorkspace struct{ osWorkspace }

func (failingRemoveWorkspace) Remove(string) error { return errors.New("directory is busy") }

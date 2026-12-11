package storage_test

import (
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewAudioStoreScopesKeysWhenPrefixSet(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewAudioStore(t.Context(), storage.Settings{MusicDir: dir, AudioKeyPrefix: "staging/"}, slog.Default(), librarytest.DiscardFSCallMetrics())
	if err != nil {
		t.Fatalf("NewAudioStore: %v", err)
	}

	outsideRef := "prod-user/a/b/c.mp3"
	outsidePath := filepath.Join(dir, outsideRef)
	if err := os.MkdirAll(filepath.Dir(outsidePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outsidePath, []byte("audio"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := store.Delete(t.Context(), outsideRef); err != nil {
		t.Fatalf("delete outside the prefix should no-op: %v", err)
	}
	if _, err := os.Stat(outsidePath); err != nil {
		t.Fatalf("file outside the prefix must survive: %v", err)
	}
}

func TestNewAudioStoreFailsWhenOCISettingsAreBroken(t *testing.T) {
	cfg := storage.Settings{
		OCIS3Endpoint:  "https://objectstorage.example.com/with/a/path",
		OCIS3AccessKey: "key",
		OCIS3SecretKey: "secret",
		OCIS3Bucket:    "bucket",
		MusicDir:       t.TempDir(),
	}

	store, err := storage.NewAudioStore(t.Context(), cfg, slog.Default(), librarytest.DiscardFSCallMetrics())
	if err == nil {
		t.Fatalf("broken OCI config must not fall back to a local store, got %v", store)
	}
	if store.AudioStore != nil || store.Links != nil || store.Ages != nil {
		t.Fatalf("expected an empty backend alongside the error, got %v", store)
	}
	if !strings.Contains(err.Error(), "OCI S3") {
		t.Errorf("error %q does not name the OCI cause", err)
	}
}

func TestNewAudioStoreRejectsMisconfiguration(t *testing.T) {
	tests := []struct {
		name string
		cfg  storage.Settings
		want string
	}{
		{"no backend", storage.Settings{}, "MUSIC_DIR"},
		{"partial OCI", storage.Settings{OCIS3Endpoint: "https://e", OCIS3AccessKey: "k", OCIS3SecretKey: "s"}, "OCI_S3_BUCKET"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := storage.NewAudioStore(t.Context(), tt.cfg, slog.Default(), librarytest.DiscardFSCallMetrics())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want error naming %q, got %v", tt.want, err)
			}
		})
	}
}

func TestNewAudioStore_MusicDirTimeoutCapsAStalledOpenWithoutACallerDeadline(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewAudioStore(t.Context(), storage.Settings{MusicDir: dir, MusicDirTimeout: 100 * time.Millisecond}, slog.Default(), librarytest.DiscardFSCallMetrics())
	if err != nil {
		t.Fatalf("NewAudioStore: %v", err)
	}
	makeStalledAudio(t, dir, "stalled.opus")

	start := clock.Now()
	err = streamWithHangGuard(t, t.Context(), store, "stalled.opus")

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected MUSIC_DIR_TIMEOUT to cap the open with context.DeadlineExceeded, got %v", err)
	}
	if elapsed := clock.Now().Sub(start); elapsed > 2*time.Second {
		t.Errorf("Stream returned after %s, want roughly the 100ms MUSIC_DIR_TIMEOUT", elapsed)
	}
}

type countingFSCallMetrics struct{ refused, abandoned atomic.Int64 }

func (m *countingFSCallMetrics) FSCallRefused()   { m.refused.Add(1) }
func (m *countingFSCallMetrics) FSCallAbandoned() { m.abandoned.Add(1) }

func TestNewAudioStore_AStalledMountRefusesNewCallsInsteadOfPilingUpGoroutines(t *testing.T) {
	dir := t.TempDir()
	metrics := &countingFSCallMetrics{}
	store, err := storage.NewAudioStore(t.Context(), storage.Settings{MusicDir: dir, MusicDirTimeout: 50 * time.Millisecond}, slog.Default(), metrics)
	if err != nil {
		t.Fatalf("NewAudioStore: %v", err)
	}
	makeStalledAudio(t, dir, "stalled.opus")
	const callers = storage.MaxInFlightFilesystemCalls + 5
	errs := make(chan error, callers)
	for range callers {
		go func() {
			rc, _, err := store.Stream(t.Context(), "stalled.opus")
			if err == nil {
				_ = rc.Close()
			}
			errs <- err
		}()
	}

	timedOut, refused := 0, 0
	for range callers {
		select {
		case err := <-errs:
			switch {
			case errors.Is(err, domain.ErrStorageStalled):
				refused++
			case errors.Is(err, context.DeadlineExceeded):
				timedOut++
			default:
				t.Fatalf("Stream on a stalled mount = %v, want a deadline or ErrStorageStalled", err)
			}
		case <-timingtest.After(stallHangGuard):
			t.Fatal("a Stream call on a stalled mount never returned")
		}
	}

	held := metrics.abandoned.Load()
	if held > storage.MaxInFlightFilesystemCalls {
		t.Errorf("calls that held a slot = %d, want at most %d", held, storage.MaxInFlightFilesystemCalls)
	}
	if got := metrics.refused.Load(); got != int64(refused) {
		t.Errorf("refused-call metric = %d, want %d", got, refused)
	}
	if timedOut+refused != callers {
		t.Errorf("timed out %d and refused %d, want %d callers in all", timedOut, refused, callers)
	}
	if early := int64(timedOut) - held; early < 0 {
		t.Errorf("timed out %d but %d held a slot, want every slot holder to time out", timedOut, held)
	}
}

func fillGateWithStalledCalls(t *testing.T, store ports.AudioStore, metrics *countingFSCallMetrics) {
	t.Helper()
	deadline := clock.Now().Add(stallHangGuard)
	for held := metrics.abandoned.Load(); held < storage.MaxInFlightFilesystemCalls; held = metrics.abandoned.Load() {
		if clock.Now().After(deadline) {
			t.Fatalf("only %d of %d slots are held by stalled calls", held, storage.MaxInFlightFilesystemCalls)
		}
		missing := int(storage.MaxInFlightFilesystemCalls - held)
		done := make(chan struct{}, missing)
		for range missing {
			go func() {
				_, _, _ = store.Stream(t.Context(), "stalled.opus")
				done <- struct{}{}
			}()
		}
		for range missing {
			<-done
		}
	}
}

func fullGateStore(t *testing.T) (ports.AudioStore, *countingFSCallMetrics) {
	t.Helper()
	dir := t.TempDir()
	metrics := &countingFSCallMetrics{}
	store, err := storage.NewAudioStore(t.Context(), storage.Settings{MusicDir: dir, MusicDirTimeout: time.Second}, slog.Default(), metrics)
	if err != nil {
		t.Fatalf("NewAudioStore: %v", err)
	}
	makeStalledAudio(t, dir, "stalled.opus")
	fillGateWithStalledCalls(t, store, metrics)
	return store, metrics
}

func TestNewAudioStore_AFullGateRefusesALiveCallWithoutTakingASlot(t *testing.T) {
	store, metrics := fullGateStore(t)
	abandonedBefore, refusedBefore := metrics.abandoned.Load(), metrics.refused.Load()

	_, _, err := store.Stream(t.Context(), "stalled.opus")

	if !errors.Is(err, domain.ErrStorageStalled) {
		t.Fatalf("Stream on a full gate = %v, want ErrStorageStalled", err)
	}
	if got := metrics.refused.Load(); got != refusedBefore+1 {
		t.Errorf("refused-call metric = %d, want %d", got, refusedBefore+1)
	}
	if got := metrics.abandoned.Load(); got != abandonedBefore {
		t.Errorf("abandoned-call metric = %d, want %d: a refused call holds no slot", got, abandonedBefore)
	}
}

func TestNewAudioStore_ACallWhoseDeadlinePassedBeforeTheGateTimesOutWithoutHoldingASlot(t *testing.T) {
	store, metrics := fullGateStore(t)
	abandonedBefore, refusedBefore := metrics.abandoned.Load(), metrics.refused.Load()
	expired, cancel := context.WithDeadline(t.Context(), clock.Now().Add(-time.Second))
	defer cancel()

	_, _, err := store.Stream(expired, "stalled.opus")

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Stream with an expired deadline = %v, want context.DeadlineExceeded", err)
	}
	if got := metrics.abandoned.Load(); got != abandonedBefore {
		t.Errorf("abandoned-call metric = %d, want %d: the expired call held no slot", got, abandonedBefore)
	}
	if got := metrics.refused.Load(); got != refusedBefore {
		t.Errorf("refused-call metric = %d, want %d: the expired call never reached the gate", got, refusedBefore)
	}
}

func TestNewFilesystemAudioStore_RefusesNilFSCallMetrics(t *testing.T) {
	dir := t.TempDir()

	timingtest.ExpectPanic(t, "construction without fs call metrics succeeded, want a panic", func() {
		storage.NewFilesystemAudioStore(dir, nil)
	})
}

func TestNewAudioStore_AnUnsetMusicDirTimeoutKeepsTheDefaultCap(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "song.opus"), []byte("audio"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewAudioStore(t.Context(), storage.Settings{MusicDir: dir}, slog.Default(), librarytest.DiscardFSCallMetrics())
	if err != nil {
		t.Fatalf("NewAudioStore: %v", err)
	}

	exists, err := store.Exists(t.Context(), "song.opus")

	if err != nil || !exists {
		t.Fatalf("Exists = %v, %v; want true with no error under the default cap", exists, err)
	}
}

func TestNewAudioStore_AMisconfiguredStoreFailsFastNamingWhatIsMissing(t *testing.T) {
	tests := []struct {
		name         string
		cfg          storage.Settings
		wantContains []string
	}{
		{
			name:         "no backend configured",
			cfg:          storage.Settings{},
			wantContains: []string{"MUSIC_DIR", "OCI_S3_ENDPOINT"},
		},
		{
			name: "incomplete OCI S3 names the missing variable",
			cfg: storage.Settings{
				OCIS3Endpoint:  "https://objectstorage.example.com",
				OCIS3AccessKey: "key",
				OCIS3SecretKey: "secret",
			},
			wantContains: []string{"OCI_S3_BUCKET", "incomplete"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, err := storage.NewAudioStore(t.Context(), tt.cfg, slog.Default(), librarytest.DiscardFSCallMetrics())
			if err == nil {
				t.Fatalf("expected startup error for misconfigured audio store, got store=%v", store)
			}
			if store.AudioStore != nil || store.Links != nil || store.Ages != nil {
				t.Fatalf("expected an empty backend alongside the error, got %v", store)
			}
			for _, want := range tt.wantContains {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err.Error(), want)
				}
			}
		})
	}
}

func TestNewAudioStore_AnEmptyKeyPrefixLeavesTheStoreUnscoped(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewAudioStore(t.Context(), storage.Settings{MusicDir: dir}, slog.Default(), librarytest.DiscardFSCallMetrics())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ref := "u/a/b/c.mp3"
	path := filepath.Join(dir, ref)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte("audio"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := store.Delete(t.Context(), ref); err != nil {
		t.Fatalf("expected delete to succeed with no prefix configured, got error: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected the file to be deleted when no prefix is configured, got: %v", err)
	}
}

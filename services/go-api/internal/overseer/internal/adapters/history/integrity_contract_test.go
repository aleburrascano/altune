package history_test

import (
	"altune/go-api/internal/overseer/internal/adapters/history"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/clock"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSlowIntegrityCheckKeepsHistoryOnDisk(t *testing.T) {
	logs := sQLiteCaptureLog(t)

	d, _ := openTempWith(t, history.Settings{CheckTimeout: time.Nanosecond})
	d.Record(context.Background(), "reliability", "up", domain.Point{At: sQLiteBase, Value: 1})

	if got := countRows(t, d, "reliability", "up"); got != 1 {
		t.Fatalf("rows after a timed-out integrity check = %d, want 1", got)
	}
	if !strings.Contains(logs.String(), "history.integrity_check_timed_out") {
		t.Fatalf("log does not name the timed-out integrity check: %s", logs.String())
	}
}

func TestCorruptFileStillFailsUnderTheIntegrityTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	if err := os.WriteFile(path, bytes.Repeat([]byte("not a sqlite database "), 400), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}

	if _, err := history.OpenStore(context.Background(), path, clock.Now, clock.NewTicker, history.Settings{}); err == nil {
		t.Fatal("sqlite.Open accepted a corrupt file")
	}
}

package vmfacts_test

import (
	"altune/go-api/internal/overseer/internal/adapters/vmfacts"
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fullFacts = `{
  "checked_at": "2026-12-03T10:00:00Z",
  "tier": "staging",
  "disk_free_bytes": 21474836480,
  "newest_base_backup": "2026-12-02T03:00:00Z",
  "newest_dump": "2026-12-03T02:30:00Z",
  "limits": {"disk_min_free_bytes": 3221225472, "base_backup_max_age_hours": 192, "dump_max_age_hours": 26}
}`

func writeFacts(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "vm-facts.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write facts: %v", err)
	}
	return path
}

func TestReader_ReadsEveryFactAndLimit(t *testing.T) {
	got, err := vmfacts.NewReader(writeFacts(t, fullFacts)).ReadVMStorageFacts(context.Background())
	if err != nil {
		t.Fatalf("ReadVMStorageFacts: %v", err)
	}

	want := domain.VMStorageFacts{
		CheckedAt:       time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
		DiskFreeBytes:   21474836480,
		DiskKnown:       true,
		BaseBackupAt:    time.Date(2026, 12, 2, 3, 0, 0, 0, time.UTC),
		BaseBackupKnown: true,
		DumpAt:          time.Date(2026, 12, 3, 2, 30, 0, 0, time.UTC),
		DumpKnown:       true,
		Limits: domain.VMStorageLimits{
			DiskMinFreeBytes: 3221225472,
			BaseBackupMaxAge: 192 * time.Hour,
			DumpMaxAge:       26 * time.Hour,
		},
	}
	if got != want {
		t.Errorf("facts = %+v, want %+v", got, want)
	}
}

func TestReader_NullFactsAreUnknownNotZero(t *testing.T) {
	body := `{"checked_at":"2026-12-03T10:00:00Z","disk_free_bytes":null,"newest_base_backup":null,"newest_dump":null,
"limits":{"disk_min_free_bytes":1,"base_backup_max_age_hours":2,"dump_max_age_hours":3}}`

	got, err := vmfacts.NewReader(writeFacts(t, body)).ReadVMStorageFacts(context.Background())
	if err != nil {
		t.Fatalf("ReadVMStorageFacts: %v", err)
	}

	if got.DiskKnown || got.BaseBackupKnown || got.DumpKnown {
		t.Errorf("facts = %+v, want every fact unknown", got)
	}
}

func TestReader_ADiskOfZeroBytesIsKnown(t *testing.T) {
	body := strings.Replace(fullFacts, "21474836480", "0", 1)

	got, err := vmfacts.NewReader(writeFacts(t, body)).ReadVMStorageFacts(context.Background())
	if err != nil {
		t.Fatalf("ReadVMStorageFacts: %v", err)
	}

	if !got.DiskKnown || got.DiskFreeBytes != 0 {
		t.Errorf("disk = %d known = %v, want a known zero", got.DiskFreeBytes, got.DiskKnown)
	}
}

func TestReader_RefusesAFileItCannotTrust(t *testing.T) {
	cases := map[string]string{
		"not json":           "not json",
		"empty":              "",
		"no checked_at":      strings.Replace(fullFacts, `"checked_at": "2026-12-03T10:00:00Z",`, "", 1),
		"no limits":          `{"checked_at":"2026-12-03T10:00:00Z","disk_free_bytes":1}`,
		"a zero age limit":   strings.Replace(fullFacts, `"dump_max_age_hours": 26`, `"dump_max_age_hours": 0`, 1),
		"a zero disk floor":  strings.Replace(fullFacts, `3221225472`, `0`, 1),
		"a bad timestamp":    strings.Replace(fullFacts, `2026-12-03T02:30:00Z`, `yesterday`, 1),
		"a string for bytes": strings.Replace(fullFacts, `21474836480`, `"lots"`, 1),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := vmfacts.NewReader(writeFacts(t, body)).ReadVMStorageFacts(context.Background())

			if !domain.IsSourceDown(err) {
				t.Errorf("err = %v, want a source-down error", err)
			}
		})
	}
}

func TestReader_AMissingFileIsSourceDown(t *testing.T) {
	_, err := vmfacts.NewReader(filepath.Join(t.TempDir(), "absent.json")).ReadVMStorageFacts(context.Background())

	if !domain.IsSourceDown(err) || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want source-down wrapping not-exist", err)
	}
}

func TestReader_ADirectoryInPlaceOfTheFileIsSourceDown(t *testing.T) {
	_, err := vmfacts.NewReader(t.TempDir()).ReadVMStorageFacts(context.Background())

	if !domain.IsSourceDown(err) {
		t.Errorf("err = %v, want a source-down error", err)
	}
}

func TestReader_AnOversizedFileIsRefused(t *testing.T) {
	body := strings.Replace(fullFacts, `"tier": "staging"`, `"tier": "`+strings.Repeat("x", 70<<10)+`"`, 1)

	_, err := vmfacts.NewReader(writeFacts(t, body)).ReadVMStorageFacts(context.Background())

	if !domain.IsSourceDown(err) {
		t.Errorf("err = %v, want a source-down error", err)
	}
}

func TestReader_ACancelledContextIsNotSourceDown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := vmfacts.NewReader(writeFacts(t, fullFacts)).ReadVMStorageFacts(ctx)

	if !errors.Is(err, context.Canceled) || domain.IsSourceDown(err) {
		t.Errorf("err = %v, want context.Canceled and not source-down", err)
	}
}

func TestReader_ARenamedInFileIsReadWhole(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vm-facts.json")
	reader := vmfacts.NewReader(path)
	for _, body := range []string{fullFacts, strings.Replace(fullFacts, "21474836480", "1", 1)} {
		tmp := filepath.Join(dir, ".tmp")
		if err := os.WriteFile(tmp, []byte(body), 0o600); err != nil {
			t.Fatalf("write temp: %v", err)
		}
		if err := os.Rename(tmp, path); err != nil {
			t.Fatalf("rename: %v", err)
		}

		if _, err := reader.ReadVMStorageFacts(context.Background()); err != nil {
			t.Fatalf("ReadVMStorageFacts after a rename: %v", err)
		}
	}
}

package vmfacts

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	opRead       = "read vm storage facts"
	maxFactsSize = 64 << 10
)

var (
	ErrMalformed = errors.New("vmfacts: facts file is malformed")
	errTooLarge  = errors.New("vmfacts: facts file is too large")
)

type Reader struct {
	path string
}

func NewReader(path string) *Reader {
	return &Reader{path: path}
}

type fileLimits struct {
	DiskMinFreeBytes      int64 `json:"disk_min_free_bytes"`
	BaseBackupMaxAgeHours int64 `json:"base_backup_max_age_hours"`
	DumpMaxAgeHours       int64 `json:"dump_max_age_hours"`
}

type fileFacts struct {
	CheckedAt        time.Time  `json:"checked_at"`
	DiskFreeBytes    *int64     `json:"disk_free_bytes"`
	NewestBaseBackup *time.Time `json:"newest_base_backup"`
	NewestDump       *time.Time `json:"newest_dump"`
	Limits           fileLimits `json:"limits"`
}

func (r *Reader) ReadVMStorageFacts(ctx context.Context) (domain.VMStorageFacts, error) {
	if err := ctx.Err(); err != nil {
		return domain.VMStorageFacts{}, fmt.Errorf("vmfacts: %w", err)
	}
	raw, err := readCapped(r.path)
	if err != nil {
		return domain.VMStorageFacts{}, &domain.SourceDownError{Op: opRead, Err: err}
	}
	var f fileFacts
	if err := json.Unmarshal(raw, &f); err != nil {
		return domain.VMStorageFacts{}, &domain.SourceDownError{Op: opRead, Err: fmt.Errorf("%w: %w", ErrMalformed, err)}
	}
	if f.CheckedAt.IsZero() || f.Limits.DiskMinFreeBytes <= 0 || f.Limits.BaseBackupMaxAgeHours <= 0 || f.Limits.DumpMaxAgeHours <= 0 {
		return domain.VMStorageFacts{}, &domain.SourceDownError{Op: opRead, Err: fmt.Errorf("%w: checked_at and every limit must be set", ErrMalformed)}
	}
	return toFacts(f), nil
}

func toFacts(f fileFacts) domain.VMStorageFacts {
	out := domain.VMStorageFacts{
		CheckedAt: f.CheckedAt,
		Limits: domain.VMStorageLimits{
			DiskMinFreeBytes: f.Limits.DiskMinFreeBytes,
			BaseBackupMaxAge: time.Duration(f.Limits.BaseBackupMaxAgeHours) * time.Hour,
			DumpMaxAge:       time.Duration(f.Limits.DumpMaxAgeHours) * time.Hour,
		},
	}
	if f.DiskFreeBytes != nil {
		out.DiskFreeBytes, out.DiskKnown = *f.DiskFreeBytes, true
	}
	if f.NewestBaseBackup != nil {
		out.BaseBackupAt, out.BaseBackupKnown = *f.NewestBaseBackup, true
	}
	if f.NewestDump != nil {
		out.DumpAt, out.DumpKnown = *f.NewestDump, true
	}
	return out
}

func readCapped(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("vmfacts: open: %w", err)
	}
	defer func() { _ = file.Close() }()
	raw, err := io.ReadAll(io.LimitReader(file, maxFactsSize+1))
	if err != nil {
		return nil, fmt.Errorf("vmfacts: read: %w", err)
	}
	if len(raw) > maxFactsSize {
		return nil, errTooLarge
	}
	return raw, nil
}

package service

import (
	"altune/api/overseer/internal/domain"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	vmStorageBucketID        = "vmstorage"
	seriesVMDiskFree         = "disk_free_bytes"
	seriesVMBaseBackupAge    = "base_backup_age_hours"
	seriesVMDumpAge          = "dump_age_hours"
	vmStorageBytesPerMiB     = 1 << 20
	defaultVMFactsMaxAge     = 90 * time.Minute
	vmStorageAlertLogMessage = "overseer.vmstorage.alert"
	vmStorageClearLogMessage = "overseer.vmstorage.alert_cleared"
)

var errVMStorageOff = errors.New("vmstorage: monitor off")

type vmStorageReader interface {
	ReadVMStorageFacts(ctx context.Context) (domain.VMStorageFacts, error)
}

type VMStorageBucket struct {
	domain.Inert
	reader     vmStorageReader
	off        bool
	series     domain.Series
	now        clock.Func
	maxAge     time.Duration
	mu         sync.RWMutex
	last       *domain.VMStorageReading
	unreadable bool
	reason     string
	updated    time.Time
	firing     map[string]bool
}

type VMStorageDeps struct {
	Reader      vmStorageReader
	Now         clock.Func
	MaxFactsAge time.Duration
}

func NewVMStorageBucket(deps VMStorageDeps) *VMStorageBucket {
	maxAge := deps.MaxFactsAge
	if maxAge <= 0 {
		maxAge = defaultVMFactsMaxAge
	}
	reader, off := deps.Reader, false
	if reader == nil {
		reader, off = vmStorageOffReader{}, true
	}
	return &VMStorageBucket{
		reader: reader,
		off:    off,
		series: domain.DiscardSeries{},
		now:    deps.Now,
		maxAge: maxAge,
		firing: map[string]bool{},
	}
}

type vmStorageOffReader struct{}

func (vmStorageOffReader) ReadVMStorageFacts(context.Context) (domain.VMStorageFacts, error) {
	return domain.VMStorageFacts{}, &domain.SourceDownError{Op: "read vm storage facts", Err: errVMStorageOff}
}

func (b *VMStorageBucket) Meta() domain.Meta {
	return domain.Meta{ID: vmStorageBucketID, Title: "VM storage"}
}

func (b *VMStorageBucket) UseSeries(s domain.Series) { b.series = s }

func (b *VMStorageBucket) KeySeries() string {
	if b.off {
		return ""
	}
	return seriesVMDiskFree
}

func (b *VMStorageBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	if b.off {
		return nil, nil
	}
	facts, err := b.reader.ReadVMStorageFacts(ctx)
	if err != nil && ctx.Err() != nil {
		return nil, fmt.Errorf("vmstorage: read cancelled: %w", err)
	}
	if err != nil {
		b.markUnreadable(ctx, err)
		return nil, fmt.Errorf("vmstorage: facts unreadable: %w", err)
	}
	at := b.now().UTC()
	reading := evaluateVMStorage(facts, at, b.maxAge)
	b.mu.Lock()
	b.last, b.unreadable, b.reason, b.updated = &reading, false, "", at
	b.mu.Unlock()
	b.settleAlerts(ctx, reading.Breaches)
	b.recordSeries(ctx, reading, at)
	return nil, nil
}

func (b *VMStorageBucket) Store(context.Context, []domain.Signal) {}

func (b *VMStorageBucket) recordSeries(ctx context.Context, r domain.VMStorageReading, at time.Time) {
	if r.DiskKnown {
		b.series.Record(ctx, vmStorageBucketID, seriesVMDiskFree, domain.Point{At: at, Value: float64(r.DiskFreeBytes)})
	}
	if r.BaseBackupKnown {
		b.series.Record(ctx, vmStorageBucketID, seriesVMBaseBackupAge, domain.Point{At: at, Value: r.BaseBackupAge.Hours()})
	}
	if r.DumpKnown {
		b.series.Record(ctx, vmStorageBucketID, seriesVMDumpAge, domain.Point{At: at, Value: r.DumpAge.Hours()})
	}
}

func (b *VMStorageBucket) markUnreadable(ctx context.Context, err error) {
	b.mu.Lock()
	b.unreadable = true
	b.reason = domain.Classify(err)
	kinds := []string{domain.VMStorageFactsUnreadable}
	for kind := range b.firing {
		kinds = append(kinds, kind)
	}
	b.mu.Unlock()
	b.settleAlerts(ctx, kinds)
}

func (b *VMStorageBucket) settleAlerts(ctx context.Context, breaches []string) {
	now := make(map[string]bool, len(breaches))
	for _, kind := range breaches {
		now[kind] = true
	}
	b.mu.Lock()
	var raised, cleared []string
	for kind := range now {
		if !b.firing[kind] {
			raised = append(raised, kind)
		}
	}
	for kind := range b.firing {
		if !now[kind] {
			cleared = append(cleared, kind)
		}
	}
	b.firing = now
	b.mu.Unlock()
	for _, kind := range raised {
		slog.ErrorContext(ctx, vmStorageAlertLogMessage, "kind", kind)
	}
	for _, kind := range cleared {
		slog.InfoContext(ctx, vmStorageClearLogMessage, "kind", kind)
	}
}

func evaluateVMStorage(f domain.VMStorageFacts, now time.Time, maxAge time.Duration) domain.VMStorageReading {
	r := domain.VMStorageReading{
		CheckedAt:       f.CheckedAt,
		DiskFreeBytes:   f.DiskFreeBytes,
		DiskKnown:       f.DiskKnown,
		BaseBackupKnown: f.BaseBackupKnown,
		DumpKnown:       f.DumpKnown,
		Limits:          f.Limits,
		Breaches:        []string{},
	}
	if f.BaseBackupKnown {
		r.BaseBackupAge = now.Sub(f.BaseBackupAt)
	}
	if f.DumpKnown {
		r.DumpAge = now.Sub(f.DumpAt)
	}
	if now.Sub(f.CheckedAt) > maxAge {
		r.Breaches = append(r.Breaches, domain.VMStorageBreachFactsStale)
	}
	if !f.DiskKnown || f.DiskFreeBytes < f.Limits.DiskMinFreeBytes {
		r.Breaches = append(r.Breaches, domain.VMStorageBreachDiskFree)
	}
	if !f.BaseBackupKnown || overWholeHours(r.BaseBackupAge, f.Limits.BaseBackupMaxAge) {
		r.Breaches = append(r.Breaches, domain.VMStorageBreachBaseBackupAge)
	}
	if !f.DumpKnown || overWholeHours(r.DumpAge, f.Limits.DumpMaxAge) {
		r.Breaches = append(r.Breaches, domain.VMStorageBreachDumpAge)
	}
	return r
}

func overWholeHours(age, limit time.Duration) bool {
	return age/time.Hour > limit/time.Hour
}

type VMStorageData struct {
	Reading *domain.VMStorageReading
	Stale   bool
	Off     bool
}

func (b *VMStorageBucket) Snapshot() domain.Snapshot {
	b.mu.RLock()
	last, unreadable, reason, updated := b.last, b.unreadable, b.reason, b.updated
	b.mu.RUnlock()
	severity, headline := vmStorageGrade(b.off, unreadable, last)
	state := domain.StaleState(unreadable, last != nil)
	if b.off {
		state = domain.StateLive
	}
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     state,
		Reason:    reason,
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      VMStorageData{Reading: last, Stale: unreadable, Off: b.off},
	}
}

func vmStorageGrade(off, unreadable bool, last *domain.VMStorageReading) (domain.Severity, string) {
	switch {
	case off:
		return domain.SeverityOK, "vm storage monitor off on this host"
	case unreadable:
		return domain.SeverityCritical, "vm storage facts unreadable: disk, base backup and dump ages unknown"
	case last == nil:
		return domain.SeverityOK, "no vm storage reading yet"
	}
	return vmReadingGrade(*last)
}

func vmReadingGrade(last domain.VMStorageReading) (domain.Severity, string) {
	headline := fmt.Sprintf("disk %s free · base backup %s old · dump %s old",
		vmDiskText(last), vmBaseAgeText(last), vmDumpAgeText(last))
	switch {
	case last.Breached(domain.VMStorageBreachFactsStale), last.Breached(domain.VMStorageBreachDiskFree):
		return domain.SeverityCritical, headline
	case last.Breached(domain.VMStorageBreachBaseBackupAge), last.Breached(domain.VMStorageBreachDumpAge):
		return domain.SeverityWarn, headline
	default:
		return domain.SeverityOK, headline
	}
}

func vmDiskText(r domain.VMStorageReading) string {
	if !r.DiskKnown {
		return "unknown"
	}
	return fmt.Sprintf("%d MiB", r.DiskFreeBytes/vmStorageBytesPerMiB)
}

func vmBaseAgeText(r domain.VMStorageReading) string {
	if !r.BaseBackupKnown {
		return "unknown"
	}
	return hoursText(r.BaseBackupAge)
}

func vmDumpAgeText(r domain.VMStorageReading) string {
	if !r.DumpKnown {
		return "unknown"
	}
	return hoursText(r.DumpAge)
}

func hoursText(age time.Duration) string {
	return fmt.Sprintf("%dh", int64(age/time.Hour))
}

func (VMStorageData) IsBucketData() {}

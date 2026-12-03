package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/logging"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

var vmNow = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

type fakeVMReader struct {
	mu    sync.Mutex
	facts domain.VMStorageFacts
	err   error
}

func (f *fakeVMReader) ReadVMStorageFacts(context.Context) (domain.VMStorageFacts, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.facts, f.err
}

func (f *fakeVMReader) set(facts domain.VMStorageFacts, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.facts, f.err = facts, err
}

func vmHealthyFacts() domain.VMStorageFacts {
	return domain.VMStorageFacts{
		CheckedAt:       vmNow.Add(-10 * time.Minute),
		DiskFreeBytes:   20 << 30,
		DiskKnown:       true,
		BaseBackupAt:    vmNow.Add(-30 * time.Hour),
		BaseBackupKnown: true,
		DumpAt:          vmNow.Add(-5 * time.Hour),
		DumpKnown:       true,
		Limits: domain.VMStorageLimits{
			DiskMinFreeBytes: 3 << 30,
			BaseBackupMaxAge: 192 * time.Hour,
			DumpMaxAge:       26 * time.Hour,
		},
	}
}

func vmBucketOver(reader *fakeVMReader) *service.VMStorageBucket {
	return service.NewVMStorageBucket(service.VMStorageDeps{
		Reader: reader,
		Now:    func() time.Time { return vmNow },
	})
}

func vmCollect(t *testing.T, b *service.VMStorageBucket) {
	t.Helper()
	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
}

func vmSnapData(t *testing.T, snap domain.Snapshot) service.VMStorageData {
	t.Helper()
	data, ok := snap.Data.(service.VMStorageData)
	if !ok {
		t.Fatalf("snapshot data is %T, want service.VMStorageData", snap.Data)
	}
	return data
}

func vmBreaches(t *testing.T, b *service.VMStorageBucket) []string {
	t.Helper()
	data := vmSnapData(t, b.Snapshot())
	if data.Reading == nil {
		t.Fatal("no reading")
	}
	return data.Reading.Breaches
}

func TestVMStorageBucket_HealthyFactsAreLiveAndOK(t *testing.T) {
	reader := &fakeVMReader{}
	reader.set(vmHealthyFacts(), nil)
	b := vmBucketOver(reader)

	vmCollect(t, b)

	snap := b.Snapshot()
	if snap.State != domain.StateLive || snap.Severity != domain.SeverityOK {
		t.Errorf("state = %q severity = %q, want live and ok", snap.State, snap.Severity)
	}
	for _, want := range []string{"20480 MiB", "base backup 30h", "dump 5h"} {
		if !strings.Contains(snap.Headline, want) {
			t.Errorf("headline = %q, want it to say %q", snap.Headline, want)
		}
	}
	if got := vmBreaches(t, b); len(got) != 0 {
		t.Errorf("breaches = %v, want none", got)
	}
}

func TestVMStorageBucket_EachFactBreachesPastItsOpsLimitAndNotAtIt(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(f *domain.VMStorageFacts)
		want   string
		wantOK bool
		sev    domain.Severity
	}{
		{"disk at the floor", func(f *domain.VMStorageFacts) { f.DiskFreeBytes = 3 << 30 }, domain.VMStorageBreachDiskFree, true, domain.SeverityOK},
		{"disk one byte under the floor", func(f *domain.VMStorageFacts) { f.DiskFreeBytes = 3<<30 - 1 }, domain.VMStorageBreachDiskFree, false, domain.SeverityCritical},
		{"base backup at 192 hours", func(f *domain.VMStorageFacts) { f.BaseBackupAt = vmNow.Add(-192*time.Hour - 59*time.Minute) }, domain.VMStorageBreachBaseBackupAge, true, domain.SeverityOK},
		{"base backup at 193 hours", func(f *domain.VMStorageFacts) { f.BaseBackupAt = vmNow.Add(-193 * time.Hour) }, domain.VMStorageBreachBaseBackupAge, false, domain.SeverityWarn},
		{"dump at 26 hours", func(f *domain.VMStorageFacts) { f.DumpAt = vmNow.Add(-26*time.Hour - 59*time.Minute) }, domain.VMStorageBreachDumpAge, true, domain.SeverityOK},
		{"dump at 27 hours", func(f *domain.VMStorageFacts) { f.DumpAt = vmNow.Add(-27 * time.Hour) }, domain.VMStorageBreachDumpAge, false, domain.SeverityWarn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			facts := vmHealthyFacts()
			tc.mutate(&facts)
			reader := &fakeVMReader{}
			reader.set(facts, nil)
			b := vmBucketOver(reader)

			vmCollect(t, b)

			breaches := vmBreaches(t, b)
			if got := containsKind(breaches, tc.want); got == tc.wantOK {
				t.Errorf("breaches = %v, breached %q = %v, want %v", breaches, tc.want, got, !tc.wantOK)
			}
			if got := b.Snapshot().Severity; got != tc.sev {
				t.Errorf("severity = %q, want %q", got, tc.sev)
			}
		})
	}
}

func containsKind(kinds []string, kind string) bool {
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

func TestVMStorageBucket_AnUnknownFactIsABreachNotHealthy(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(f *domain.VMStorageFacts)
		want   string
		sev    domain.Severity
	}{
		{"disk unknown", func(f *domain.VMStorageFacts) { f.DiskKnown = false }, domain.VMStorageBreachDiskFree, domain.SeverityCritical},
		{"base backup unknown", func(f *domain.VMStorageFacts) { f.BaseBackupKnown = false }, domain.VMStorageBreachBaseBackupAge, domain.SeverityWarn},
		{"dump unknown", func(f *domain.VMStorageFacts) { f.DumpKnown = false }, domain.VMStorageBreachDumpAge, domain.SeverityWarn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			facts := vmHealthyFacts()
			tc.mutate(&facts)
			reader := &fakeVMReader{}
			reader.set(facts, nil)
			b := vmBucketOver(reader)

			vmCollect(t, b)

			if !containsKind(vmBreaches(t, b), tc.want) {
				t.Errorf("breaches = %v, want %q", vmBreaches(t, b), tc.want)
			}
			snap := b.Snapshot()
			if snap.Severity != tc.sev {
				t.Errorf("severity = %q, want %q", snap.Severity, tc.sev)
			}
			if !strings.Contains(snap.Headline, "unknown") {
				t.Errorf("headline = %q, want it to say unknown", snap.Headline)
			}
		})
	}
}

func TestVMStorageBucket_StaleFactsAreCriticalEvenWhenEveryNumberLooksFine(t *testing.T) {
	facts := vmHealthyFacts()
	facts.CheckedAt = vmNow.Add(-91 * time.Minute)
	reader := &fakeVMReader{}
	reader.set(facts, nil)
	b := vmBucketOver(reader)

	vmCollect(t, b)

	if !containsKind(vmBreaches(t, b), domain.VMStorageBreachFactsStale) {
		t.Errorf("breaches = %v, want %q", vmBreaches(t, b), domain.VMStorageBreachFactsStale)
	}
	if got := b.Snapshot().Severity; got != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical", got)
	}
}

func TestVMStorageBucket_FactsAtTheStalenessBudgetAreNotStale(t *testing.T) {
	facts := vmHealthyFacts()
	facts.CheckedAt = vmNow.Add(-90 * time.Minute)
	reader := &fakeVMReader{}
	reader.set(facts, nil)
	b := vmBucketOver(reader)

	vmCollect(t, b)

	if containsKind(vmBreaches(t, b), domain.VMStorageBreachFactsStale) {
		t.Errorf("breaches = %v, facts exactly at the budget are not stale", vmBreaches(t, b))
	}
}

func TestVMStorageBucket_TheStalenessBudgetIsConfigurable(t *testing.T) {
	facts := vmHealthyFacts()
	facts.CheckedAt = vmNow.Add(-10 * time.Minute)
	reader := &fakeVMReader{}
	reader.set(facts, nil)
	b := service.NewVMStorageBucket(service.VMStorageDeps{
		Reader:      reader,
		Now:         func() time.Time { return vmNow },
		MaxFactsAge: 5 * time.Minute,
	})

	vmCollect(t, b)

	if !containsKind(vmBreaches(t, b), domain.VMStorageBreachFactsStale) {
		t.Errorf("breaches = %v, want facts_stale past a 5 minute budget", vmBreaches(t, b))
	}
}

func TestVMStorageBucket_AMissingFactsFileIsCriticalAndSourceDown(t *testing.T) {
	reader := &fakeVMReader{}
	reader.set(domain.VMStorageFacts{}, &domain.SourceDownError{Op: "read vm storage facts", Err: errors.New("no such file")})
	b := vmBucketOver(reader)

	if _, err := b.Collect(context.Background()); err == nil {
		t.Fatal("Collect succeeded without a facts file")
	}

	snap := b.Snapshot()
	if snap.State != domain.StateSourceDown || snap.Reason != domain.ReasonDown {
		t.Errorf("state = %q reason = %q, want source_down and down", snap.State, snap.Reason)
	}
	if snap.Severity != domain.SeverityCritical {
		t.Errorf("severity = %q, want critical: an unknown is not healthy", snap.Severity)
	}
	if !strings.Contains(snap.Headline, "unreadable") {
		t.Errorf("headline = %q, want it to say the facts are unreadable", snap.Headline)
	}
}

func TestVMStorageBucket_ALostFileAfterAGoodReadStaysCriticalAndRecovers(t *testing.T) {
	reader := &fakeVMReader{}
	reader.set(vmHealthyFacts(), nil)
	b := vmBucketOver(reader)
	vmCollect(t, b)

	reader.set(domain.VMStorageFacts{}, &domain.SourceDownError{Op: "read vm storage facts", Err: errors.New("gone")})
	if _, err := b.Collect(context.Background()); err == nil {
		t.Fatal("Collect succeeded with the file gone")
	}
	lost := b.Snapshot()
	if lost.Severity != domain.SeverityCritical || lost.State != domain.StateSourceDown {
		t.Errorf("severity = %q state = %q, want critical and source_down", lost.Severity, lost.State)
	}
	if data := vmSnapData(t, lost); data.Reading == nil || !data.Stale {
		t.Errorf("data = %+v, want the last reading kept and marked stale", data)
	}

	reader.set(vmHealthyFacts(), nil)
	vmCollect(t, b)
	if snap := b.Snapshot(); snap.Severity != domain.SeverityOK || snap.State != domain.StateLive {
		t.Errorf("severity = %q state = %q after recovery, want ok and live", snap.Severity, snap.State)
	}
}

func TestVMStorageBucket_NoReadYetIsStaleAndOK(t *testing.T) {
	b := vmBucketOver(&fakeVMReader{})

	snap := b.Snapshot()

	if snap.State != domain.StateStale || snap.Severity != domain.SeverityOK {
		t.Errorf("state = %q severity = %q, want stale and ok before the first read", snap.State, snap.Severity)
	}
}

func TestVMStorageBucket_WithoutAReaderTheMonitorIsOffLiveAndOK(t *testing.T) {
	b := service.NewVMStorageBucket(service.VMStorageDeps{Now: func() time.Time { return vmNow }})

	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}

	snap := b.Snapshot()
	if snap.State != domain.StateLive || snap.Severity != domain.SeverityOK {
		t.Errorf("state = %q severity = %q, want live and ok", snap.State, snap.Severity)
	}
	if !strings.Contains(snap.Headline, "monitor off") {
		t.Errorf("headline = %q, want it to say the monitor is off", snap.Headline)
	}
	if !vmSnapData(t, snap).Off {
		t.Error("data.Off = false, want true")
	}
	if got := b.KeySeries(); got != "" {
		t.Errorf("KeySeries = %q, want none while the monitor is off", got)
	}
}

func TestVMStorageCollectRecordsTheDiskFreeUnderItsKeySeries(t *testing.T) {
	reader := &fakeVMReader{}
	reader.set(vmHealthyFacts(), nil)
	b := vmBucketOver(reader)
	log := &pointLog{}
	b.UseSeries(log)

	vmCollect(t, b)

	if got := b.KeySeries(); got != "disk_free_bytes" {
		t.Fatalf("KeySeries = %q, want disk_free_bytes", got)
	}
	if got := log.points["vmstorage/disk_free_bytes"]; len(got) != 1 || got[0] != float64(20<<30) {
		t.Errorf("disk_free_bytes points = %v, want one point of 20 GiB", got)
	}
	if got := log.points["vmstorage/base_backup_age_hours"]; len(got) != 1 || got[0] != 30 {
		t.Errorf("base_backup_age_hours points = %v, want one point of 30", got)
	}
	if got := log.points["vmstorage/dump_age_hours"]; len(got) != 1 || got[0] != 5 {
		t.Errorf("dump_age_hours points = %v, want one point of 5", got)
	}
}

func TestVMStorageBucket_UnknownFactsRecordNoPoint(t *testing.T) {
	facts := vmHealthyFacts()
	facts.DiskKnown, facts.BaseBackupKnown, facts.DumpKnown = false, false, false
	reader := &fakeVMReader{}
	reader.set(facts, nil)
	b := vmBucketOver(reader)
	log := &pointLog{}
	b.UseSeries(log)

	vmCollect(t, b)

	if len(log.points) != 0 {
		t.Errorf("recorded %v for unknown facts, want no points", log.points)
	}
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	t.Cleanup(logging.Swap(slog.New(slog.NewJSONHandler(buf, nil))))
	return buf
}

func TestVMStorageBucket_AnAlertLogsOnceWhenItStartsAndOnceWhenItClears(t *testing.T) {
	buf := captureLogs(t)
	facts := vmHealthyFacts()
	facts.DiskFreeBytes = 1 << 30
	reader := &fakeVMReader{}
	reader.set(facts, nil)
	b := vmBucketOver(reader)

	vmCollect(t, b)
	vmCollect(t, b)

	if got := strings.Count(buf.String(), `"msg":"overseer.vmstorage.alert"`); got != 1 {
		t.Fatalf("alert lines = %d, want 1 for a breach that persists:\n%s", got, buf.String())
	}
	if !strings.Contains(buf.String(), `"kind":"disk_free"`) || !strings.Contains(buf.String(), `"level":"ERROR"`) {
		t.Errorf("log = %s, want an ERROR line naming kind disk_free", buf.String())
	}

	reader.set(vmHealthyFacts(), nil)
	vmCollect(t, b)

	if got := strings.Count(buf.String(), `"msg":"overseer.vmstorage.alert_cleared"`); got != 1 {
		t.Errorf("cleared lines = %d, want 1:\n%s", got, buf.String())
	}
}

func TestVMStorageBucket_AnUnreadableFileDoesNotClearABreachItCannotSee(t *testing.T) {
	buf := captureLogs(t)
	facts := vmHealthyFacts()
	facts.DiskFreeBytes = 1 << 30
	reader := &fakeVMReader{}
	reader.set(facts, nil)
	b := vmBucketOver(reader)
	vmCollect(t, b)

	reader.set(domain.VMStorageFacts{}, &domain.SourceDownError{Op: "read vm storage facts", Err: errors.New("gone")})
	if _, err := b.Collect(context.Background()); err == nil {
		t.Fatal("Collect succeeded with the file gone")
	}
	reader.set(facts, nil)
	vmCollect(t, b)

	if strings.Contains(buf.String(), `"kind":"disk_free"`) && strings.Count(buf.String(), `"kind":"disk_free"`) != 1 {
		t.Errorf("disk_free was logged more than once:\n%s", buf.String())
	}
	if got := strings.Count(buf.String(), `"msg":"overseer.vmstorage.alert_cleared"`); got != 1 {
		t.Errorf("cleared lines = %d, want only facts_unreadable cleared:\n%s", got, buf.String())
	}
}

func TestVMStorageBucket_ACancelledReadIsNotAnAlert(t *testing.T) {
	buf := captureLogs(t)
	reader := &fakeVMReader{}
	reader.set(domain.VMStorageFacts{}, context.Canceled)
	b := vmBucketOver(reader)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := b.Collect(ctx); err == nil {
		t.Fatal("Collect succeeded on a cancelled context")
	}

	if strings.Contains(buf.String(), "overseer.vmstorage.alert") {
		t.Errorf("log = %s, a cancelled read is not a fault", buf.String())
	}
	if got := b.Snapshot().Severity; got != domain.SeverityOK {
		t.Errorf("severity = %q, want ok", got)
	}
}

func TestVMStorageBucket_AMissingFileLogsAnAlert(t *testing.T) {
	buf := captureLogs(t)
	reader := &fakeVMReader{}
	reader.set(domain.VMStorageFacts{}, &domain.SourceDownError{Op: "read vm storage facts", Err: errors.New("no such file")})
	b := vmBucketOver(reader)

	if _, err := b.Collect(context.Background()); err == nil {
		t.Fatal("Collect succeeded without a facts file")
	}

	if !strings.Contains(buf.String(), `"kind":"facts_unreadable"`) {
		t.Errorf("log = %s, want an alert of kind facts_unreadable", buf.String())
	}
}

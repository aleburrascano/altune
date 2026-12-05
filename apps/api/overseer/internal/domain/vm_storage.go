package domain

import "time"

const (
	VMStorageBreachDiskFree      = "disk_free"
	VMStorageBreachBaseBackupAge = "base_backup_age"
	VMStorageBreachDumpAge       = "dump_age"
	VMStorageBreachFactsStale    = "facts_stale"
	VMStorageFactsUnreadable     = "facts_unreadable"
)

type VMStorageLimits struct {
	DiskMinFreeBytes int64
	BaseBackupMaxAge time.Duration
	DumpMaxAge       time.Duration
}

type VMStorageFacts struct {
	CheckedAt       time.Time
	DiskFreeBytes   int64
	DiskKnown       bool
	BaseBackupAt    time.Time
	BaseBackupKnown bool
	DumpAt          time.Time
	DumpKnown       bool
	Limits          VMStorageLimits
}

type VMStorageReading struct {
	CheckedAt       time.Time
	DiskFreeBytes   int64
	DiskKnown       bool
	BaseBackupAge   time.Duration
	BaseBackupKnown bool
	DumpAge         time.Duration
	DumpKnown       bool
	Limits          VMStorageLimits
	Breaches        []string
}

func (r VMStorageReading) Breached(kind string) bool {
	for _, b := range r.Breaches {
		if b == kind {
			return true
		}
	}
	return false
}

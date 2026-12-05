package domain

import "time"

const (
	PostgresBreachWALSize         = "wal_size"
	PostgresBreachArchiveBacklog  = "archive_backlog"
	PostgresBreachArchiverFailing = "archiver_failing"
)

type PostgresLimits struct {
	WALBytes     int64
	ArchiveReady int
}

type PostgresHealth struct {
	Enabled         bool
	CheckedAt       time.Time
	WALBytes        int64
	ArchiveReady    int
	ArchiverFailing bool
	Limits          PostgresLimits
	Breaches        []string
}

func (h PostgresHealth) Breached(kind string) bool {
	for _, b := range h.Breaches {
		if b == kind {
			return true
		}
	}
	return false
}

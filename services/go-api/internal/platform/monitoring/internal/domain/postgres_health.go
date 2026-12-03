package domain

import "errors"

const (
	MaxPostgresWALBytes     int64 = 512 << 20
	MaxPostgresArchiveReady       = 3
)

var ErrPostgresHealthUnavailable = errors.New("postgres health unavailable")

type PostgresBreach string

const (
	BreachWALSize         PostgresBreach = "wal_size"
	BreachArchiveBacklog  PostgresBreach = "archive_backlog"
	BreachArchiverFailing PostgresBreach = "archiver_failing"
)

type PostgresHealth struct {
	WALBytes        int64
	ArchiveReady    int
	ArchiverFailing bool
}

func (h PostgresHealth) Breaches() []PostgresBreach {
	var out []PostgresBreach
	if h.WALBytes > MaxPostgresWALBytes {
		out = append(out, BreachWALSize)
	}
	if h.ArchiveReady > MaxPostgresArchiveReady {
		out = append(out, BreachArchiveBacklog)
	}
	if h.ArchiverFailing {
		out = append(out, BreachArchiverFailing)
	}
	return out
}

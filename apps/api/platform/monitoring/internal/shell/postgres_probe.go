package shell

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	postgresHealthReadTTL         = 10 * time.Second
	postgresUnreadableEscalation  = 3
	postgresBytesPerMiB           = 1 << 20
	postgresHealthConditionPrefix = "postgres_"
)

type postgresProbe struct {
	reader ports.PostgresHealthReader
	clock  clock.Func

	mu        sync.Mutex
	attempted time.Time
	last      *core.PostgresHealth
	failures  int
}

func (p *postgresProbe) read(ctx context.Context) (health core.PostgresHealth, known bool, failures int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.clock.UTC()
	if p.attempted.IsZero() || now.Sub(p.attempted) >= postgresHealthReadTTL {
		p.refresh(ctx, now)
	}
	if p.last == nil {
		return core.PostgresHealth{}, false, p.failures
	}
	return *p.last, true, p.failures
}

func (p *postgresProbe) refresh(ctx context.Context, now time.Time) {
	p.attempted = now
	fresh, err := p.reader.PostgresHealth(ctx)
	if err != nil {
		p.failures++
		slog.WarnContext(ctx, "postgres health alert read failed", logging.KeyError, err, "consecutive_failures", p.failures)
		return
	}
	p.failures = 0
	p.last = &fresh
}

func postgresConditions(reader ports.PostgresHealthReader, clk clock.Func) []core.Condition {
	if reader == nil {
		return nil
	}
	p := &postgresProbe{reader: reader, clock: clk}
	return []core.Condition{
		postgresBreachCondition(p, core.BreachWALSize, "altune postgres WAL too large", walSizeMessage),
		postgresBreachCondition(p, core.BreachArchiveBacklog, "altune postgres WAL archive backlog", archiveBacklogMessage),
		postgresBreachCondition(p, core.BreachArchiverFailing, "altune postgres WAL archiver failing", archiverFailingMessage),
		postgresUnreadableCondition(p),
	}
}

func postgresBreachCondition(p *postgresProbe, breach core.PostgresBreach, title string, message func(core.PostgresHealth) string) core.Condition {
	return core.Condition{
		Key: postgresHealthConditionPrefix + string(breach),
		Eval: func(ctx context.Context) *core.Alert {
			health, known, _ := p.read(ctx)
			if !known {
				return nil
			}
			for _, b := range health.Breaches() {
				if b == breach {
					return &core.Alert{Title: title, Message: message(health), Severity: core.SeverityWatch}
				}
			}
			return nil
		},
	}
}

func postgresUnreadableCondition(p *postgresProbe) core.Condition {
	return core.Condition{
		Key: postgresHealthConditionPrefix + "unreadable",
		Eval: func(ctx context.Context) *core.Alert {
			_, _, failures := p.read(ctx)
			if failures < postgresUnreadableEscalation {
				return nil
			}
			return &core.Alert{
				Title:    "altune postgres health unreadable",
				Message:  fmt.Sprintf("the postgres health query failed %d consecutive times; WAL and archiver status unknown", failures),
				Severity: core.SeverityWatch,
			}
		},
	}
}

func walSizeMessage(h core.PostgresHealth) string {
	return fmt.Sprintf("pg_wal holds %d MiB, over the %d MiB ceiling; archiving is not keeping up and the disk will fill",
		h.WALBytes/postgresBytesPerMiB, core.MaxPostgresWALBytes/postgresBytesPerMiB)
}

func archiveBacklogMessage(h core.PostgresHealth) string {
	return fmt.Sprintf("%d WAL segments are waiting to be archived, limit is %d", h.ArchiveReady, core.MaxPostgresArchiveReady)
}

func archiverFailingMessage(core.PostgresHealth) string {
	return "the last WAL archive attempt failed (see pg_stat_archiver and the postgres container log)"
}

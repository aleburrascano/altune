package service

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/platform/monitoring/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/logging"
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
	last      *domain.PostgresHealth
	failures  int
}

func (p *postgresProbe) read(ctx context.Context) (health domain.PostgresHealth, known bool, failures int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.clock.UTC()
	if p.attempted.IsZero() || now.Sub(p.attempted) >= postgresHealthReadTTL {
		p.refresh(ctx, now)
	}
	if p.last == nil {
		return domain.PostgresHealth{}, false, p.failures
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

func postgresConditions(reader ports.PostgresHealthReader, clk clock.Func) []domain.Condition {
	if reader == nil {
		return nil
	}
	p := &postgresProbe{reader: reader, clock: clk}
	return []domain.Condition{
		postgresBreachCondition(p, domain.BreachWALSize, "altune postgres WAL too large", walSizeMessage),
		postgresBreachCondition(p, domain.BreachArchiveBacklog, "altune postgres WAL archive backlog", archiveBacklogMessage),
		postgresBreachCondition(p, domain.BreachArchiverFailing, "altune postgres WAL archiver failing", archiverFailingMessage),
		postgresUnreadableCondition(p),
	}
}

func postgresBreachCondition(p *postgresProbe, breach domain.PostgresBreach, title string, message func(domain.PostgresHealth) string) domain.Condition {
	return domain.Condition{
		Key: postgresHealthConditionPrefix + string(breach),
		Eval: func(ctx context.Context) *domain.Alert {
			health, known, _ := p.read(ctx)
			if !known {
				return nil
			}
			for _, b := range health.Breaches() {
				if b == breach {
					return &domain.Alert{Title: title, Message: message(health), Severity: domain.SeverityWatch}
				}
			}
			return nil
		},
	}
}

func postgresUnreadableCondition(p *postgresProbe) domain.Condition {
	return domain.Condition{
		Key: postgresHealthConditionPrefix + "unreadable",
		Eval: func(ctx context.Context) *domain.Alert {
			_, _, failures := p.read(ctx)
			if failures < postgresUnreadableEscalation {
				return nil
			}
			return &domain.Alert{
				Title:    "altune postgres health unreadable",
				Message:  fmt.Sprintf("the postgres health query failed %d consecutive times; WAL and archiver status unknown", failures),
				Severity: domain.SeverityWatch,
			}
		},
	}
}

func walSizeMessage(h domain.PostgresHealth) string {
	return fmt.Sprintf("pg_wal holds %d MiB, over the %d MiB ceiling; archiving is not keeping up and the disk will fill",
		h.WALBytes/postgresBytesPerMiB, domain.MaxPostgresWALBytes/postgresBytesPerMiB)
}

func archiveBacklogMessage(h domain.PostgresHealth) string {
	return fmt.Sprintf("%d WAL segments are waiting to be archived, limit is %d", h.ArchiveReady, domain.MaxPostgresArchiveReady)
}

func archiverFailingMessage(domain.PostgresHealth) string {
	return "the last WAL archive attempt failed (see pg_stat_archiver and the postgres container log)"
}

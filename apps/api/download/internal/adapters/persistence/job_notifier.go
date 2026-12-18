package persistence

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const notifierReconnectDelay = time.Second

const notifierCloseTimeout = 2 * time.Second

type PostgresJobNotifier struct {
	pool  *pgxpool.Pool
	sleep clock.Sleeper
}

var _ ports.JobNotifier = (*PostgresJobNotifier)(nil)

var ErrNotifierSleeperRequired = errors.New("job notifier needs a sleeper")

func NewPostgresJobNotifier(pool *pgxpool.Pool, sleep clock.Sleeper) (*PostgresJobNotifier, error) {
	if sleep == nil {
		return nil, fmt.Errorf("NewPostgresJobNotifier: %w", ErrNotifierSleeperRequired)
	}
	return &PostgresJobNotifier{pool: pool, sleep: sleep}, nil
}

func MustNewPostgresJobNotifier(pool *pgxpool.Pool, sleep clock.Sleeper) *PostgresJobNotifier {
	notifier, err := NewPostgresJobNotifier(pool, sleep)
	if err != nil {
		panic(err)
	}
	return notifier
}

func (n *PostgresJobNotifier) Listen(ctx context.Context, wake chan<- struct{}) {
	for ctx.Err() == nil {
		n.listenOnce(ctx, wake)
		if n.sleep(ctx, notifierReconnectDelay) != nil {
			return
		}
	}
}

func warnNotifierCannotListen(ctx context.Context, err error) {
	if ctx.Err() == nil {
		slog.WarnContext(ctx, "acquisition.notifier_listen_failed", logging.KeyError, err)
	}
}

func (n *PostgresJobNotifier) listenOnce(ctx context.Context, wake chan<- struct{}) {
	conn, err := database.OpenListener(ctx, n.pool)
	if err != nil {
		warnNotifierCannotListen(ctx, err)
		return
	}
	defer closeListenConn(ctx, conn)

	if _, err := conn.Exec(ctx, "LISTEN "+acquisitionJobChannel); err != nil {
		warnNotifierCannotListen(ctx, err)
		return
	}
	wakeWorkers(wake)
	for {
		if _, err := conn.WaitForNotification(ctx); err != nil {
			return
		}
		wakeWorkers(wake)
	}
}

func closeListenConn(ctx context.Context, conn *pgx.Conn) {
	closeCtx, cancel := background.Detach(ctx, notifierCloseTimeout)
	defer cancel()
	if err := conn.Close(closeCtx); err != nil {
		slog.WarnContext(ctx, "acquisition.notifier_close_failed", logging.KeyError, err)
	}
}

func wakeWorkers(wake chan<- struct{}) {
	select {
	case wake <- struct{}{}:
	default:
	}
}

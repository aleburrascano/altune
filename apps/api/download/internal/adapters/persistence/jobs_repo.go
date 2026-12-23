package persistence

import (
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const acquisitionJobChannel = "acquisition_jobs"

type PostgresJobQueue struct {
	*jobEnqueuer
	*jobLeases
}

var (
	_ ports.DownloadQueue    = (*PostgresJobQueue)(nil)
	_ ports.QueueDepthReader = (*PostgresJobQueue)(nil)
	_ ports.UpgradeJobQueue  = (*PostgresJobQueue)(nil)
)

var ErrJobQueueRequeuerRequired = errors.New("job queue needs a track requeuer")

func NewPostgresJobQueue(pool *pgxpool.Pool, requeuer ports.RequeueRules) (*PostgresJobQueue, error) {
	if requeuer == nil {
		return nil, fmt.Errorf("NewPostgresJobQueue: %w", ErrJobQueueRequeuerRequired)
	}
	return &PostgresJobQueue{
		jobEnqueuer: &jobEnqueuer{pool: pool, requeuer: requeuer},
		jobLeases:   &jobLeases{pool: pool, requeuer: requeuer},
	}, nil
}

func MustNewPostgresJobQueue(pool *pgxpool.Pool, requeuer ports.RequeueRules) *PostgresJobQueue {
	queue, err := NewPostgresJobQueue(pool, requeuer)
	if err != nil {
		panic(err)
	}
	return queue
}

func trackUUIDs(trackIDs []ids.TrackId) []uuid.UUID {
	out := make([]uuid.UUID, len(trackIDs))
	for i, id := range trackIDs {
		out[i] = id.UUID()
	}
	return out
}

const ensureJobRowsSQL = `INSERT INTO download_jobs (track_id) SELECT id FROM library_track_acquisition WHERE id = ANY($1) ORDER BY id FOR UPDATE ON CONFLICT (track_id) DO NOTHING`

func requeueTracks(ctx context.Context, tx pgx.Tx, requeuer ports.TrackRequeueStep, trackIDs []ids.TrackId) error {
	if err := requeuer.RequeueStep(trackIDs).Run(ctx, tx); err != nil {
		return storeError("mark the tracks pending", err)
	}
	return nil
}

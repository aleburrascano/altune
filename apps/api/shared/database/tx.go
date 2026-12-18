package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxWork func(ctx context.Context, tx pgx.Tx) error

func NoTxWork(context.Context, pgx.Tx) error { return nil }

type Step struct{ work TxWork }

func StepOf(work TxWork) Step { return Step{work: work} }

func (s Step) Run(ctx context.Context, tx pgx.Tx) error { return s.work(ctx, tx) }

func InTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	if err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{AccessMode: pgx.ReadWrite}, fn); err != nil {
		return fmt.Errorf("begin tx func: %w", err)
	}
	return nil
}

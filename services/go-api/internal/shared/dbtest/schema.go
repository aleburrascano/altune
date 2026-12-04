package dbtest

import (
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	schemaPrefix       = "testdb_"
	staleSchemaAge     = 6 * time.Hour
	schemaSetupTimeout = 2 * time.Minute
	schemaDropTimeout  = 10 * time.Second
	buildingSuffix     = "_building"
	grantsMigration    = "052_app_role_grants.sql"
)

func packageSchemaID() string {
	sum := sha256.Sum256([]byte(strconv.Itoa(os.Getpid()) + "\x00" + os.Args[0]))
	return hex.EncodeToString(sum[:8])
}

func packageSchemaURL(base string) (string, error) {
	id := packageSchemaID()
	ctx, cancel := context.WithTimeout(context.Background(), schemaSetupTimeout)
	defer cancel()

	conn, err := pgx.Connect(ctx, base)
	if err != nil {
		return "", fmt.Errorf("connect to create the test schema: %w", err)
	}
	defer func() { _ = conn.Close(context.Background()) }()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(hashtext($1))", id); err != nil {
		return "", fmt.Errorf("lock the test schema %s: %w", id, err)
	}
	name, err := findOrCreateSchema(ctx, conn, id)
	if err != nil {
		return "", err
	}
	return withSearchPath(base, name)
}

func findOrCreateSchema(ctx context.Context, conn *pgx.Conn, id string) (string, error) {
	var name string
	err := conn.QueryRow(ctx, `SELECT nspname FROM pg_namespace WHERE nspname LIKE $1`, schemaPrefix+"%\\_"+id).Scan(&name)
	if err == nil {
		return name, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("look up the test schema %s: %w", id, err)
	}
	if err := dropStaleSchemas(ctx, conn); err != nil {
		return "", err
	}
	name = fmt.Sprintf("%s%d_%s", schemaPrefix, clock.Now().Unix(), id)
	quoted := pgx.Identifier{name}.Sanitize()
	building := pgx.Identifier{name + buildingSuffix}.Sanitize()
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+building); err != nil {
		return "", fmt.Errorf("create schema %s: %w", name, err)
	}
	if err := migrateSchema(ctx, conn, building); err != nil {
		dropCtx, cancel := background.Detach(ctx, schemaDropTimeout)
		defer cancel()
		_, _ = conn.Exec(dropCtx, "DROP SCHEMA IF EXISTS "+building+" CASCADE")
		return "", fmt.Errorf("prepare schema %s: %w", name, err)
	}
	if _, err := conn.Exec(ctx, "ALTER SCHEMA "+building+" RENAME TO "+quoted); err != nil {
		return "", fmt.Errorf("publish schema %s: %w", name, err)
	}
	return name, nil
}

func migrateSchema(ctx context.Context, conn *pgx.Conn, quoted string) error {
	if _, err := conn.Exec(ctx, "SET search_path TO "+quoted+", public"); err != nil {
		return fmt.Errorf("select it: %w", err)
	}
	if err := applyMigrations(ctx, conn); err != nil {
		return fmt.Errorf("migrate it: %w", err)
	}
	return nil
}

func withSearchPath(base, schema string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	query := parsed.Query()
	query.Set("search_path", schema+",public")
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func applyMigrations(ctx context.Context, conn *pgx.Conn) error {
	dir, err := migrationsDir()
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(files)
	for _, file := range files {
		if filepath.Base(file) == grantsMigration {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", filepath.Base(file), err)
		}
		inline := strings.ReplaceAll(string(raw), "CONCURRENTLY ", "")
		if _, err := conn.Exec(ctx, inline); err != nil {
			return fmt.Errorf("apply %s: %w", filepath.Base(file), err)
		}
	}
	return nil
}

func migrationsDir() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("locate the migrations next to the dbtest package")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations"), nil
}

func dropStaleSchemas(ctx context.Context, conn *pgx.Conn) error {
	rows, err := conn.Query(ctx, `SELECT nspname FROM pg_namespace WHERE nspname LIKE $1`, schemaPrefix+"%")
	if err != nil {
		return fmt.Errorf("list test schemas: %w", err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("list test schemas: %w", err)
	}
	for _, name := range names {
		if !schemaIsStale(name, clock.Now()) {
			continue
		}
		if _, err := conn.Exec(ctx, "DROP SCHEMA IF EXISTS "+pgx.Identifier{name}.Sanitize()+" CASCADE"); err != nil {
			return fmt.Errorf("drop stale schema %s: %w", name, err)
		}
	}
	return nil
}

func schemaIsStale(name string, now time.Time) bool {
	stamp, _, found := strings.Cut(strings.TrimPrefix(name, schemaPrefix), "_")
	if !found {
		return false
	}
	created, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return false
	}
	return now.Sub(time.Unix(created, 0)) > staleSchemaAge
}

func requireSchemaURL(t testing.TB, base string) string {
	t.Helper()
	scoped, err := packageSchemaURL(base)
	if err != nil {
		t.Fatalf("prepare this package's test schema: %v", err)
	}
	return scoped
}

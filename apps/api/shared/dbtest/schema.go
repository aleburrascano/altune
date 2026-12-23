package dbtest

import (
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	if err := migrateSchema(ctx, conn, building, ""); err != nil {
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

func migrateSchema(ctx context.Context, conn *pgx.Conn, quoted, through string) error {
	if _, err := conn.Exec(ctx, "SET search_path TO "+quoted+", public, extensions"); err != nil {
		return fmt.Errorf("select it: %w", err)
	}
	if err := applyMigrations(ctx, conn, through); err != nil {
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

func applyMigrations(ctx context.Context, conn *pgx.Conn, through string) error {
	dir, err := migrationsDir()
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(files)
	files, err = migrationsThrough(files, dir, through)
	if err != nil {
		return err
	}
	for _, file := range files {
		if filepath.Base(file) == grantsMigration {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", filepath.Base(file), err)
		}
		if err := applyMigration(ctx, conn, withoutConcurrently(raw)); err != nil {
			return fmt.Errorf("apply %s: %w", filepath.Base(file), err)
		}
	}
	return nil
}

func migrationsThrough(sorted []string, dir, last string) ([]string, error) {
	if last == "" {
		return sorted, nil
	}
	at := slices.Index(sorted, filepath.Join(dir, last))
	if at < 0 {
		return nil, fmt.Errorf("no migration named %s", last)
	}
	return sorted[:at+1], nil
}

func PoolMigratedThrough(t testing.TB, last string) *pgxpool.Pool {
	t.Helper()
	base := databaseURLWithoutSchema(t)
	conn, err := pgx.Connect(t.Context(), base)
	if err != nil {
		t.Fatalf("connect to create a schema migrated through %s: %v", last, err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	sum := sha256.Sum256([]byte(packageSchemaID() + "\x00" + t.Name()))
	name := fmt.Sprintf("%s%d_through_%s", schemaPrefix, clock.Now().Unix(), hex.EncodeToString(sum[:8]))
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(t.Context(), "CREATE SCHEMA "+quoted); err != nil {
		t.Fatalf("create schema %s: %v", name, err)
	}
	t.Cleanup(func() { dropSchema(t, base, quoted) })
	if err := migrateSchema(t.Context(), conn, quoted, last); err != nil {
		t.Fatalf("prepare schema %s: %v", name, err)
	}
	scoped, err := withSearchPath(base, name)
	if err != nil {
		t.Fatalf("scope the pool to %s: %v", name, err)
	}
	pool, err := database.NewPool(t.Context(), scoped, 0)
	if err != nil {
		t.Fatalf("connect to %s: %v", name, err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func dropSchema(t testing.TB, base, quoted string) {
	ctx, cancel := background.Detach(t.Context(), schemaDropTimeout)
	defer cancel()
	conn, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Errorf("connect to drop schema %s: %v", quoted, err)
		return
	}
	defer func() { _ = conn.Close(context.Background()) }()
	if _, err := conn.Exec(ctx, "DROP SCHEMA IF EXISTS "+quoted+" CASCADE"); err != nil {
		t.Errorf("drop schema %s: %v", quoted, err)
	}
}

func withoutConcurrently(raw []byte) string {
	return strings.ReplaceAll(string(raw), "CONCURRENTLY ", "")
}

func RunMigration(t testing.TB, pool *pgxpool.Pool, name string) {
	t.Helper()
	dir, err := migrationsDir()
	if err != nil {
		t.Fatalf("find the migrations: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read the migration: %v", err)
	}
	acquired, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatalf("acquire a connection for %s: %v", name, err)
	}
	conn := acquired.Hijack()
	defer func() { _ = conn.Close(context.Background()) }()
	if err := applyMigration(t.Context(), conn, withoutConcurrently(raw)); err != nil {
		t.Fatalf("apply %s: %v", name, err)
	}
}

var noTransactionMarker = regexp.MustCompile(`(?mi)^[[:space:]]*--[[:space:]]*migrate:no-transaction[[:space:]]*$`)

func applyMigration(ctx context.Context, conn *pgx.Conn, sql string) error {
	statements := []string{sql}
	if noTransactionMarker.MatchString(sql) {
		statements = splitStatements(sql)
	}
	for _, statement := range statements {
		if _, err := conn.Exec(ctx, statement); err != nil {
			return fmt.Errorf("run %q: %w", firstLine(statement), err)
		}
	}
	return nil
}

func firstLine(statement string) string {
	line, _, _ := strings.Cut(statement, "\n")
	return line
}

func splitStatements(sql string) []string {
	var statements []string
	start := 0
	for i := 0; i < len(sql); {
		switch {
		case strings.HasPrefix(sql[i:], "--"):
			i += skipPast(sql[i:], "\n")
		case strings.HasPrefix(sql[i:], "/*"):
			i += skipPast(sql[i+2:], "*/") + 2
		case sql[i] == '\'':
			i += skipQuoted(sql[i:])
		case sql[i] == '$':
			i += skipDollarQuoted(sql[i:])
		case sql[i] == ';':
			statements = appendStatement(statements, sql[start:i])
			i++
			start = i
		default:
			i++
		}
	}
	return appendStatement(statements, sql[start:])
}

func appendStatement(statements []string, text string) []string {
	if strings.TrimSpace(stripLineComments(text)) == "" {
		return statements
	}
	return append(statements, strings.TrimSpace(text))
}

func stripLineComments(text string) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func skipPast(text, end string) int {
	at := strings.Index(text, end)
	if at < 0 {
		return len(text)
	}
	return at + len(end)
}

func skipQuoted(text string) int {
	for i := 1; i < len(text); i++ {
		if text[i] != '\'' {
			continue
		}
		if i+1 < len(text) && text[i+1] == '\'' {
			i++
			continue
		}
		return i + 1
	}
	return len(text)
}

var dollarTag = regexp.MustCompile(`^\$[A-Za-z_]*\$`)

func skipDollarQuoted(text string) int {
	tag := dollarTag.FindString(text)
	if tag == "" {
		return 1
	}
	return len(tag) + skipPast(text[len(tag):], tag)
}

func migrationsDir() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("locate the migrations next to the dbtest package")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "migrations"), nil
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

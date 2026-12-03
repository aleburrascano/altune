package handler_test

import (
	"altune/go-api/internal/overseer/internal/adapters/handler"
	"altune/go-api/internal/overseer/internal/adapters/supabase"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/logging"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

const ownerID = "00000000-0000-0000-0000-000000000001"

const (
	ownerToken    = "valid-owner-token"
	nonOwnerToken = "valid-nonowner-token"
)

type fakeVerifier struct {
	subjects map[string]string
}

func newFakeVerifier() fakeVerifier {
	return fakeVerifier{subjects: map[string]string{
		ownerToken:    ownerID,
		nonOwnerToken: "99999999-9999-9999-9999-999999999999",
	}}
}

func (v fakeVerifier) Verify(_ context.Context, token string) (supabase.Claims, error) {
	if sub, ok := v.subjects[token]; ok {
		return supabase.Claims{Subject: sub}, nil
	}
	return supabase.Claims{}, errors.New("invalid token")
}

type stubBucket struct {
	domain.Inert
	id    domain.BucketID
	state domain.State
}

func (s stubBucket) Meta() domain.Meta                                { return domain.Meta{ID: s.id, Title: string(s.id)} }
func (s stubBucket) Collect(context.Context) ([]domain.Signal, error) { return nil, nil }
func (s stubBucket) Store(context.Context, []domain.Signal)           {}
func (s stubBucket) Snapshot() domain.Snapshot {
	return domain.Snapshot{ID: s.id, Title: string(s.id), State: s.state, Data: service.HeartbeatData{}}
}

type panicBucket struct{ domain.Inert }

func (panicBucket) Meta() domain.Meta                                { return domain.Meta{ID: "boom", Title: "Boom"} }
func (panicBucket) Collect(context.Context) ([]domain.Signal, error) { return nil, nil }
func (panicBucket) Store(context.Context, []domain.Signal)           {}
func (panicBucket) Snapshot() domain.Snapshot                        { panic("snapshot blew up") }

type fixedRegistry struct{ buckets []domain.Bucket }

func (f fixedRegistry) Buckets() []domain.Bucket { return f.buckets }

func testStaticFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><title>Overseer</title>")},
		"assets/app.js": {Data: []byte("console.log('app')")},
	}
}

type option func(*handler.Deps)

func newServer(reg handler.Registry, opts ...option) http.Handler {
	deps := handler.Deps{
		Registry:         reg,
		Verifier:         newFakeVerifier(),
		OwnerUserID:      ownerID,
		Static:           testStaticFS(),
		ClientConfig:     handler.ClientConfig{SupabaseURL: "https://x.supabase.co", SupabaseAnonKey: "anon-key"},
		StreamInterval:   10 * time.Millisecond,
		CollectStatus:    func() domain.CollectStatus { return domain.CollectStatus{Healthy: true} },
		CredentialHealth: func() (domain.CredentialHealth, bool) { return domain.CredentialHealth{}, false },
		History:          emptyHistory{},
		Now:              clock.Now,
		NewTicker:        clock.NewTicker,
	}
	for _, opt := range opts {
		opt(&deps)
	}
	return handler.New(deps).Router()
}

func withStreamInterval(d time.Duration) option {
	return func(deps *handler.Deps) { deps.StreamInterval = d }
}

func withOwnerUserID(id string) option {
	return func(deps *handler.Deps) { deps.OwnerUserID = id }
}

func withCollectStatus(status func() domain.CollectStatus) option {
	return func(deps *handler.Deps) { deps.CollectStatus = status }
}

func withCredentialHealth(health func() domain.CredentialHealth) option {
	return func(deps *handler.Deps) {
		deps.CredentialHealth = func() (domain.CredentialHealth, bool) { return health(), true }
	}
}

func withHistory(h handler.History) option {
	return func(deps *handler.Deps) { deps.History = h }
}

func fixedCollectStatus(status domain.CollectStatus) option {
	return withCollectStatus(func() domain.CollectStatus { return status })
}

type emptyHistory struct{}

func (emptyHistory) Names(context.Context, string) ([]string, error) { return nil, nil }

func (emptyHistory) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (emptyHistory) Minutes(context.Context, string, string, time.Time, time.Time) ([]domain.Minute, error) {
	return nil, nil
}

func (emptyHistory) Tail(context.Context, string, string, time.Time, time.Time, int) ([]domain.Point, error) {
	return nil, nil
}

type namesQuery interface {
	Names(ctx context.Context, bucket string) ([]string, error)
	Query(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Point, error)
}

type tailer interface {
	Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]domain.Point, error)
}

type minuter interface {
	Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Minute, error)
}

type adaptedHistory struct {
	namesQuery
	source any
}

func (h adaptedHistory) Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]domain.Minute, error) {
	if m, ok := h.source.(minuter); ok {
		minutes, err := m.Minutes(ctx, bucket, series, from, to)
		return minutes, errtest.Surface(err)
	}
	return nil, nil
}

func (h adaptedHistory) Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]domain.Point, error) {
	if t, ok := h.source.(tailer); ok {
		points, err := t.Tail(ctx, bucket, series, from, to, limit)
		return points, errtest.Surface(err)
	}
	points, err := h.Query(ctx, bucket, series, from, to)
	if err != nil {
		return nil, err
	}
	if len(points) > limit {
		points = points[len(points)-limit:]
	}
	return points, nil
}

func withSeries(source namesQuery) option {
	return withHistory(adaptedHistory{namesQuery: source, source: source})
}

func do(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func withOwner(r *http.Request) *http.Request {
	r.Header.Set("Authorization", "Bearer "+ownerToken)
	return r
}

func captureSlog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	t.Cleanup(logging.Swap(slog.New(slog.NewJSONHandler(&buf, nil))))
	return &buf
}

func logRecordsNamed(buf *bytes.Buffer, name string) []map[string]any {
	var found []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n")) {
		var rec map[string]any
		if err := json.Unmarshal(line, &rec); err != nil {
			continue
		}
		if rec["msg"] == name {
			found = append(found, rec)
		}
	}
	return found
}

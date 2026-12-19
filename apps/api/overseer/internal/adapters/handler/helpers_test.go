package handler_test

import (
	"altune/api/overseer/internal/adapters/handler"
	"altune/api/overseer/internal/adapters/tokenverify"
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/logging"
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

func (v fakeVerifier) Verify(_ context.Context, token string) (tokenverify.Claims, error) {
	if sub, ok := v.subjects[token]; ok {
		return tokenverify.Claims{Subject: sub}, nil
	}
	return tokenverify.Claims{}, errors.New("invalid token")
}

type stubBucket struct {
	core.Inert
	id    core.BucketID
	state core.State
}

func (s stubBucket) Meta() core.Meta                                { return core.Meta{ID: s.id, Title: string(s.id)} }
func (s stubBucket) Collect(context.Context) ([]core.Signal, error) { return nil, nil }
func (s stubBucket) Store(context.Context, []core.Signal)           {}
func (s stubBucket) Snapshot() core.Snapshot {
	return core.Snapshot{ID: s.id, Title: string(s.id), State: s.state, Data: shell.HeartbeatData{}}
}

type panicBucket struct{ core.Inert }

func (panicBucket) Meta() core.Meta                                { return core.Meta{ID: "boom", Title: "Boom"} }
func (panicBucket) Collect(context.Context) ([]core.Signal, error) { return nil, nil }
func (panicBucket) Store(context.Context, []core.Signal)           {}
func (panicBucket) Snapshot() core.Snapshot                        { panic("snapshot blew up") }

type fixedRegistry struct{ buckets []core.Bucket }

func (f fixedRegistry) Buckets() []core.Bucket { return f.buckets }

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
		ClientConfig:     handler.ClientConfig{AuthURL: "https://x.auth.test"},
		StreamInterval:   10 * time.Millisecond,
		CollectStatus:    func() core.CollectStatus { return core.CollectStatus{Healthy: true} },
		CredentialHealth: func() (core.CredentialHealth, bool) { return core.CredentialHealth{}, false },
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

func withCollectStatus(status func() core.CollectStatus) option {
	return func(deps *handler.Deps) { deps.CollectStatus = status }
}

func withCredentialHealth(health func() core.CredentialHealth) option {
	return func(deps *handler.Deps) {
		deps.CredentialHealth = func() (core.CredentialHealth, bool) { return health(), true }
	}
}

func withHistory(h handler.History) option {
	return func(deps *handler.Deps) { deps.History = h }
}

func fixedCollectStatus(status core.CollectStatus) option {
	return withCollectStatus(func() core.CollectStatus { return status })
}

type emptyHistory struct{}

func (emptyHistory) Names(context.Context, string) ([]string, error) { return nil, nil }

func (emptyHistory) Query(context.Context, string, string, time.Time, time.Time) ([]core.Point, error) {
	return nil, nil
}

func (emptyHistory) Minutes(context.Context, string, string, time.Time, time.Time) ([]core.Minute, error) {
	return nil, nil
}

func (emptyHistory) Tail(context.Context, string, string, time.Time, time.Time, int) ([]core.Point, error) {
	return nil, nil
}

type namesQuery interface {
	Names(ctx context.Context, bucket string) ([]string, error)
	Query(ctx context.Context, bucket, series string, from, to time.Time) ([]core.Point, error)
}

type tailer interface {
	Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]core.Point, error)
}

type minuter interface {
	Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]core.Minute, error)
}

type adaptedHistory struct {
	namesQuery
	source any
}

func (h adaptedHistory) Minutes(ctx context.Context, bucket, series string, from, to time.Time) ([]core.Minute, error) {
	if m, ok := h.source.(minuter); ok {
		minutes, err := m.Minutes(ctx, bucket, series, from, to)
		return minutes, errtest.Surface(err)
	}
	return nil, nil
}

func (h adaptedHistory) Tail(ctx context.Context, bucket, series string, from, to time.Time, limit int) ([]core.Point, error) {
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

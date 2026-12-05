package contracttest_test

import (
	"altune/go-api/internal/overseer/internal/adapters/handler"
	"altune/go-api/internal/overseer/internal/adapters/tokenverify"
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/fstest"
	"time"
)

var updateFixtures = flag.Bool("update", false, "rewrite the contract fixtures from the current Go wire JSON")

const (
	contractOwnerID = "contract-owner"
	contractToken   = "contract-owner-token"
)

var contractTime = time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)

type contractVerifier struct{}

func (contractVerifier) Verify(_ context.Context, token string) (tokenverify.Claims, error) {
	if token != contractToken {
		return tokenverify.Claims{}, errors.New("invalid token")
	}
	return tokenverify.Claims{Subject: contractOwnerID}, nil
}

type contractBucket struct{ domain.Inert }

func (contractBucket) Meta() domain.Meta                                { return domain.Meta{ID: "reliability", Title: "Reliability"} }
func (contractBucket) Collect(context.Context) ([]domain.Signal, error) { return nil, nil }
func (contractBucket) Store(context.Context, []domain.Signal)           {}
func (contractBucket) KeySeries() string                                { return "latency_ms" }

func (contractBucket) Snapshot() domain.Snapshot {
	return domain.Snapshot{
		ID:        "reliability",
		Title:     "Reliability",
		State:     domain.StateSourceDown,
		Severity:  domain.SeverityWarn,
		Headline:  "p95 latency 240ms",
		Reason:    domain.ReasonDegraded,
		UpdatedAt: contractTime,
		Data:      service.ReliabilityData{Reachability: "reachable"},
	}
}

type contractRegistry struct{ bucket domain.Bucket }

func (r contractRegistry) Buckets() []domain.Bucket { return []domain.Bucket{r.bucket} }

func (r contractRegistry) Get(id domain.BucketID) (domain.Bucket, bool) {
	if id == r.bucket.Meta().ID {
		return r.bucket, true
	}
	return nil, false
}

type contractSeries struct{}

func (contractSeries) Names(context.Context, string) ([]string, error) {
	return []string{"latency_ms"}, nil
}

func (contractSeries) Query(_ context.Context, _, _ string, _, _ time.Time) ([]domain.Point, error) {
	return []domain.Point{{At: contractTime, Value: 240}}, nil
}

func (contractSeries) Minutes(_ context.Context, _, _ string, _, _ time.Time) ([]domain.Minute, error) {
	return []domain.Minute{{At: contractTime, Min: 80, Max: 410, Avg: 240}}, nil
}

func contractServer() http.Handler {
	return handler.New(handler.Deps{
		Registry:       contractRegistry{bucket: contractBucket{}},
		Verifier:       contractVerifier{},
		OwnerUserID:    contractOwnerID,
		Static:         fstest.MapFS{},
		StreamInterval: time.Second,
		History:        contractSeries{},
		Now:            clock.Now,
		NewTicker:      clock.NewTicker,
		CollectStatus: func() domain.CollectStatus {
			return domain.CollectStatus{Healthy: true, LastCycle: contractTime, OK: 8, Failed: 1}
		},
		CredentialHealth: func() (domain.CredentialHealth, bool) {
			return domain.CredentialHealth{
				LastRefresh:         contractTime,
				ConsecutiveFailures: 0,
				PersistFailed:       false,
				PasswordGrant:       true,
				LastError:           "invalid_grant",
			}, true
		},
	}).Router()
}

func contractGet(t *testing.T, srv http.Handler, path string) []byte {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+contractToken)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s = %d, want 200 (%s)", path, rec.Code, rec.Body.String())
	}
	return rec.Body.Bytes()
}

const fixtureDir = "../../../../../../apps/dashboard/src/test/fixtures"

func writeFixture(t *testing.T, path string, pretty []byte) {
	t.Helper()
	if err := os.WriteFile(path, pretty, 0o644); err != nil {
		t.Fatalf("write fixture %s: %v", path, err)
	}
}

func assertFixtureMatches(t *testing.T, path string, pretty []byte) {
	t.Helper()
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v (generate it with: go test ./internal/guard/... -run TestContract -update)", path, err)
	}
	if !bytes.Equal(pretty, want) {
		t.Errorf("%s has drifted from the Go wire JSON.\n got:\n%s\nwant:\n%s\n(if this is intentional, run: go test ./internal/guard/... -run TestContract -update, then update web/src/types.ts to match)",
			path, pretty, want)
	}
}

func pinFixture(t *testing.T, name string, wire []byte) {
	t.Helper()
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, wire, "", "  "); err != nil {
		t.Fatalf("wire JSON for %s does not parse: %v (%s)", name, err, wire)
	}
	pretty.WriteByte('\n')
	path := fixtureDir + "/" + name

	if *updateFixtures {
		writeFixture(t, path, pretty.Bytes())
		return
	}
	assertFixtureMatches(t, path, pretty.Bytes())
}

func TestContractSnapshotFixtureMatchesTheBucketsWireJSON(t *testing.T) {
	srv := contractServer()
	body := contractGet(t, srv, "/api/buckets")

	var envelope struct {
		Buckets []json.RawMessage `json:"buckets"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode /api/buckets: %v (%s)", err, body)
	}
	if len(envelope.Buckets) != 1 {
		t.Fatalf("buckets = %d, want 1", len(envelope.Buckets))
	}
	pinFixture(t, "snapshot.json", envelope.Buckets[0])
}

func TestContractSeriesFixtureMatchesTheSeriesWireJSON(t *testing.T) {
	srv := contractServer()
	body := contractGet(t, srv, "/api/buckets/reliability/series?range=7d")
	pinFixture(t, "series.json", body)
}

func TestContractHealthFixtureMatchesTheHealthWireJSON(t *testing.T) {
	srv := contractServer()
	body := contractGet(t, srv, "/api/health")
	pinFixture(t, "health.json", body)
}

func (contractSeries) Tail(_ context.Context, _, _ string, _, _ time.Time, _ int) ([]domain.Point, error) {
	return []domain.Point{{At: contractTime, Value: 240}}, nil
}

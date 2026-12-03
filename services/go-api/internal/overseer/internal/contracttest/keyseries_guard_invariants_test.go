package contracttest_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"sync"
	"testing"
	"time"
)

type recordingSeries struct {
	mu     sync.Mutex
	points []recordedPoint
}

type recordedPoint struct {
	bucket string
	series string
}

func (r *recordingSeries) Record(_ context.Context, bucket, series string, _ domain.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.points = append(r.points, recordedPoint{bucket: bucket, series: series})
}

func (r *recordingSeries) Query(context.Context, string, string, time.Time, time.Time) ([]domain.Point, error) {
	return nil, nil
}

func (r *recordingSeries) seriesNames(bucket string) map[string]bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	names := map[string]bool{}
	for _, p := range r.points {
		if p.bucket == bucket {
			names[p.series] = true
		}
	}
	return names
}

func runBucketOnce(b domain.Bucket, wrote func() bool) (cleanCollect bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	b.Start(ctx)
	for i := 0; i < 3; i++ {
		signals, err := b.Collect(ctx)
		if err == nil {
			cleanCollect = true
		}
		b.Store(context.Background(), signals)
	}
	timingtest.Within(150*time.Millisecond, wrote)
	cancel()
	b.Wait()
	return cleanCollect
}

var offlineProofByBucket = map[string]string{
	"backendperf":   "backendperf/backendperf_test.go: TestCollectRecordsEachOverallSeriesOnce",
	"cost":          "cost/cost_test.go: TestRefreshSpendRecordsOnePointOnANewReading",
	"domainquality": "domainquality/domainquality_test.go: TestCollectRecordsDiscoSuccessRateSeries",
	"postgres":      "service/postgres_test.go: TestPostgresCollectRecordsTheWALSizeUnderItsKeySeries",
	"usage":         "usage/usage_test.go: TestCollectRecordsRequestsAndUsersOncePerCompletedWindow",
	"reliability":   "reliability/reliability_test.go: TestAnsweredProbeWritesUnderTheDeclaredKeySeries",
}

func TestRealBucketsWriteUnderTheirDeclaredKeySeries(t *testing.T) {
	for _, b := range realBuckets(t) {
		b := b
		id := b.Meta().ID
		name := b.KeySeries()
		if name == "" {
			t.Logf("bucket %q has no key series: opted out of the spark feature", id)
			continue
		}
		t.Run(string(id), func(t *testing.T) {
			series := &recordingSeries{}
			b.UseSeries(series)

			cleanCollect := runBucketOnce(b, func() bool { return series.seriesNames(string(id))[name] })

			names := series.seriesNames(string(id))
			if names[name] {
				return
			}
			if cleanCollect {
				t.Errorf("bucket %q reported a clean Collect cycle but never wrote its declared KeySeries() = %q (wrote %v instead)", id, name, names)
				return
			}
			proof, hasProof := offlineProofByBucket[string(id)]
			if !hasProof {
				t.Fatalf("bucket %q needs a live reach to prove KeySeries() = %q here and has no entry in offlineProofByBucket naming the package test that proves it offline instead", id, name)
			}
			if len(names) == 0 {
				t.Skipf("bucket %q wrote no series in this run — its sources need a live go-api/OCI reach this test environment does not have; KeySeries = %q is proven offline instead by %s", id, name, proof)
			}
			t.Skipf("bucket %q wrote %v but not its declared KeySeries() = %q in this run — that series needs a live reach this test environment does not have; proven offline instead by %s", id, names, name, proof)
		})
	}
}

type keySeriesOptOutBucket struct{ domain.Inert }

func TestKeySeriesEmptyStringIsARecognisedOptOut(t *testing.T) {
	if got := (keySeriesOptOutBucket{}).KeySeries(); got != "" {
		t.Fatalf("KeySeries() = %q, want \"\" (the opt-out this test targets)", got)
	}
}

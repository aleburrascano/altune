package handler_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type filler struct{ n int }

func (f *filler) fill(v reflect.Value) {
	switch k := v.Kind(); {
	case k == reflect.String:
		f.n++
		v.SetString(fmt.Sprintf("s%d", f.n))
	case k == reflect.Bool:
		v.SetBool(true)
	case slices.Contains([]reflect.Kind{reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64}, k):
		f.n++
		v.SetInt(int64(f.n))
	case slices.Contains([]reflect.Kind{reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64}, k):
		f.n++
		v.SetUint(uint64(f.n))
	case slices.Contains([]reflect.Kind{reflect.Float32, reflect.Float64}, k):
		f.n++
		v.SetFloat(float64(f.n) + 0.5)
	case k == reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		f.fill(v.Elem())
	case k == reflect.Slice:
		s := reflect.MakeSlice(v.Type(), 2, 2)
		for i := 0; i < 2; i++ {
			f.fill(s.Index(i))
		}
		v.Set(s)
	case k == reflect.Map:
		m := reflect.MakeMap(v.Type())
		for i := 0; i < 2; i++ {
			k := reflect.New(v.Type().Key()).Elem()
			f.fill(k)
			e := reflect.New(v.Type().Elem()).Elem()
			f.fill(e)
			m.SetMapIndex(k, e)
		}
		v.Set(m)
	case k == reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			f.n++
			v.Set(reflect.ValueOf(time.Date(2026, 1, 1, 0, 0, f.n, 0, time.UTC)))
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				f.fill(v.Field(i))
			}
		}
	}
}

type payloadBucket struct {
	domain.Inert
	id   domain.BucketID
	data domain.BucketData
}

func (b payloadBucket) Meta() domain.Meta                                { return domain.Meta{ID: b.id, Title: string(b.id)} }
func (b payloadBucket) Collect(context.Context) ([]domain.Signal, error) { return nil, nil }
func (b payloadBucket) Store(context.Context, []domain.Signal)           {}
func (b payloadBucket) Snapshot() domain.Snapshot {
	return domain.Snapshot{ID: b.id, Title: string(b.id), State: domain.StateLive, Data: b.data}
}

func TestEveryBucketPayloadKeepsItsWireJSONByteForByte(t *testing.T) {
	payloads := map[string]any{
		"backendperf":   &service.BackendPerfData{},
		"cost":          &service.CostData{},
		"domainquality": &service.DomainQualityData{},
		"heartbeat":     &service.HeartbeatData{},
		"liveactivity":  &service.LiveActivityData{},
		"logs":          &service.LogsData{},
		"postgres":      &service.PostgresData{},
		"reliability":   &service.ReliabilityData{},
		"security":      &service.SecurityData{},
		"usage":         &service.UsageData{},
		"vmstorage":     &service.VMStorageData{},
	}
	for id, target := range payloads {
		t.Run(id, func(t *testing.T) {
			(&filler{}).fill(reflect.ValueOf(target).Elem())
			value := reflect.ValueOf(target).Elem().Interface().(domain.BucketData)
			srv := newServer(fixedRegistry{buckets: []domain.Bucket{payloadBucket{id: domain.BucketID(id), data: value}}})
			rec := do(srv, withOwner(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/buckets", nil)))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET /api/buckets = %d", rec.Code)
			}
			var body struct {
				Buckets []struct {
					Data json.RawMessage `json:"data"`
				} `json:"buckets"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Buckets) != 1 {
				t.Fatalf("decode body: %v (%d buckets)", err, len(body.Buckets))
			}
			want, err := os.ReadFile(filepath.Join("testdata", "payload", id+".json"))
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if got := bytes.TrimSpace(body.Buckets[0].Data); !bytes.Equal(got, bytes.TrimSpace(want)) {
				t.Fatalf("%s payload JSON changed\n got: %s\nwant: %s", id, got, want)
			}
		})
	}
}

package storage_test

import (
	"altune/go-api/internal/library/internal/adapters/storage"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/timingtest"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type s3Env struct {
	endpoint  string
	accessKey string
	secretKey string
	bucket    string
	region    string
}

func testS3Env(t *testing.T) s3Env {
	t.Helper()
	endpoint := dbtest.Getenv("OCI_S3_ENDPOINT")
	accessKey := dbtest.Getenv("OCI_S3_ACCESS_KEY")
	secretKey := dbtest.Getenv("OCI_S3_SECRET_KEY")
	bucket := dbtest.Getenv("OCI_S3_BUCKET")
	region := dbtest.Getenv("OCI_S3_REGION")

	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		t.Skip("OCI_S3_* env vars not set, skipping S3 integration test")
	}

	return s3Env{
		endpoint:  endpoint,
		accessKey: accessKey,
		secretKey: secretKey,
		bucket:    bucket,
		region:    region,
	}
}

func testObjectStore(t *testing.T) *storage.ObjectStorageAudioStore {
	t.Helper()
	env := testS3Env(t)
	store, err := storage.NewObjectStorageAudioStore(storage.ObjectStorageConfig{
		Endpoint:  env.endpoint,
		AccessKey: env.accessKey,
		SecretKey: env.secretKey,
		Bucket:    env.bucket,
		Region:    env.region,
	})
	if err != nil {
		t.Fatalf("create ObjectStorageAudioStore: %v", err)
	}
	return store
}

func testAudioRef(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("integration-test/%s.opus", t.Name())
}

func TestObjectStorageAudioStore_StoreAndStream(t *testing.T) {
	store := testObjectStore(t)
	ctx := t.Context()
	audioRef := testAudioRef(t)

	t.Cleanup(func() {
		_ = store.Delete(timingtest.CleanupContext(t), audioRef)
	})

	content := []byte("fake audio data for object-storage store-and-stream test")
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.opus")
	if err := os.WriteFile(srcPath, content, 0o644); err != nil {
		t.Fatalf("write source file: %v", err)
	}

	if err := store.Store(ctx, srcPath, audioRef); err != nil {
		t.Fatalf("Store: %v", err)
	}

	rc, size, err := store.Stream(ctx, audioRef)
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	defer func() { _ = rc.Close() }()

	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Errorf("streamed content mismatch: got %d bytes, want %d bytes", len(got), len(content))
	}
	if size != int64(len(content)) {
		t.Errorf("streamed size: got %d, want %d", size, len(content))
	}
}

func TestObjectStorageAudioStore_Exists(t *testing.T) {
	store := testObjectStore(t)
	ctx := t.Context()
	audioRef := testAudioRef(t)

	t.Cleanup(func() {
		_ = store.Delete(timingtest.CleanupContext(t), audioRef)
	})

	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.opus")
	if err := os.WriteFile(srcPath, []byte("exists-test-data"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	if err := store.Store(ctx, srcPath, audioRef); err != nil {
		t.Fatalf("Store: %v", err)
	}

	exists, err := store.Exists(ctx, audioRef)
	if err != nil {
		t.Fatalf("Exists (stored): %v", err)
	}
	if !exists {
		t.Error("expected stored object to exist, got false")
	}

	exists, err = store.Exists(ctx, "integration-test/no-such-file-ever.opus")
	if err != nil {
		t.Fatalf("Exists (missing): %v", err)
	}
	if exists {
		t.Error("expected non-existent object to return false, got true")
	}
}

func TestObjectStorageAudioStore_Delete(t *testing.T) {
	store := testObjectStore(t)
	ctx := t.Context()
	audioRef := testAudioRef(t)

	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.opus")
	if err := os.WriteFile(srcPath, []byte("to-delete-object"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	if err := store.Store(ctx, srcPath, audioRef); err != nil {
		t.Fatalf("Store: %v", err)
	}

	if err := store.Delete(ctx, audioRef); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	exists, err := store.Exists(ctx, audioRef)
	if err != nil {
		t.Fatalf("Exists after delete: %v", err)
	}
	if exists {
		t.Error("expected object to not exist after delete, got true")
	}
}

func TestObjectStorageAudioStore_ListWithAge(t *testing.T) {
	store := testObjectStore(t)
	ctx := t.Context()
	audioRef := testAudioRef(t)

	t.Cleanup(func() {
		_ = store.Delete(timingtest.CleanupContext(t), audioRef)
	})

	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.opus")
	if err := os.WriteFile(srcPath, []byte("list-with-age-data"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	before := clock.Now().Add(-time.Minute)
	if err := store.Store(ctx, srcPath, audioRef); err != nil {
		t.Fatalf("Store: %v", err)
	}

	objects, err := store.ListWithAge(ctx, "integration-test/")
	if err != nil {
		t.Fatalf("ListWithAge: %v", err)
	}
	var found *ports.ObjectAge
	for i := range objects {
		if objects[i].AudioRef == audioRef {
			found = &objects[i]
		}
	}
	if found == nil {
		t.Fatalf("expected %q among %+v", audioRef, objects)
	}
	if found.LastModified.Before(before) {
		t.Errorf("LastModified %s is before the store call at %s", found.LastModified, before)
	}
}

func TestObjectStorageAudioStore_Stream_NotFound(t *testing.T) {
	store := testObjectStore(t)
	ctx := t.Context()

	rc, _, err := store.Stream(ctx, "integration-test/nonexistent-stream-test.opus")
	if err == nil {
		_ = rc.Close()
		t.Fatal("expected error streaming non-existent object, got nil")
	}
}

package storage

import (
	"altune/api/library/internal/ports"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

const ociS3ConfigKeys = 4

type Settings struct {
	OCIS3Endpoint   string
	OCIS3AccessKey  string
	OCIS3SecretKey  string
	OCIS3Bucket     string
	OCIS3Region     string
	MusicDir        string
	MusicDirTimeout time.Duration
	AudioKeyPrefix  string
}

func (s Settings) hasOCIS3() bool {
	return s.OCIS3Endpoint != "" && s.OCIS3AccessKey != "" && s.OCIS3SecretKey != "" && s.OCIS3Bucket != ""
}

func NewAudioStore(ctx context.Context, s Settings, logger *slog.Logger, metrics ports.FSCallMetrics) (ports.AudioBackend, error) {
	backend, err := unscoped(ctx, s, logger, metrics)
	if err != nil {
		return ports.AudioBackend{}, err
	}
	if s.AudioKeyPrefix == "" {
		return backend, nil
	}
	logger.InfoContext(ctx, "audio store: scoped to key prefix", "prefix", s.AudioKeyPrefix)
	return NewScopedAudioBackend(backend, s.AudioKeyPrefix), nil
}

func unscoped(ctx context.Context, s Settings, logger *slog.Logger, metrics ports.FSCallMetrics) (ports.AudioBackend, error) {
	if missing := missingOCIS3Keys(s); len(missing) > 0 && len(missing) < ociS3ConfigKeys {
		return ports.AudioBackend{}, missingAudioStoreError(missing)
	}
	if s.hasOCIS3() {
		return newOCIBackend(ctx, s, logger)
	}
	if s.MusicDir != "" {
		logger.InfoContext(ctx, "audio store: filesystem", "dir", s.MusicDir)
		store := newFilesystemAudioStore(s.MusicDir, s.MusicDirTimeout, metrics)
		return ports.AudioBackend{AudioStore: store, Links: NoAudioLinks{}, Ages: store}, nil
	}
	return ports.AudioBackend{}, missingAudioStoreError(nil)
}

func newOCIBackend(ctx context.Context, s Settings, logger *slog.Logger) (ports.AudioBackend, error) {
	store, err := NewObjectStorageAudioStore(ObjectStorageConfig{
		Endpoint:  s.OCIS3Endpoint,
		AccessKey: s.OCIS3AccessKey,
		SecretKey: s.OCIS3SecretKey,
		Bucket:    s.OCIS3Bucket,
		Region:    s.OCIS3Region,
	})
	if err != nil {
		return ports.AudioBackend{}, fmt.Errorf("audio store: OCI S3 is configured but failed to initialize: %w", err)
	}
	logger.InfoContext(ctx, "audio store: OCI Object Storage")
	return ports.AudioBackend{AudioStore: store, Links: store, Ages: store}, nil
}

func missingOCIS3Keys(s Settings) []string {
	var missing []string
	for _, key := range []struct{ name, value string }{
		{"OCI_S3_ENDPOINT", s.OCIS3Endpoint},
		{"OCI_S3_ACCESS_KEY", s.OCIS3AccessKey},
		{"OCI_S3_SECRET_KEY", s.OCIS3SecretKey},
		{"OCI_S3_BUCKET", s.OCIS3Bucket},
	} {
		if key.value == "" {
			missing = append(missing, key.name)
		}
	}
	return missing
}

func missingAudioStoreError(missing []string) error {
	if len(missing) > 0 {
		return fmt.Errorf(
			"audio store: incomplete OCI S3 configuration, missing %s (set these for object storage, or set MUSIC_DIR for a filesystem store)",
			strings.Join(missing, ", "),
		)
	}
	return fmt.Errorf(
		"audio store: no backend configured; set MUSIC_DIR for a filesystem store, or all of OCI_S3_ENDPOINT, OCI_S3_ACCESS_KEY, OCI_S3_SECRET_KEY, OCI_S3_BUCKET for object storage",
	)
}

package downloadfromlibrary

import (
	"altune/api/download"
	"altune/api/library"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type StoredAudioReader struct {
	store library.AudioStore
}

func NewStoredAudioReader(store library.AudioStore) StoredAudioReader {
	return StoredAudioReader{store: store}
}

func (r StoredAudioReader) CopyStored(ctx context.Context, audioRef download.AudioRef, dir string) (string, error) {
	stream, _, err := r.store.Stream(ctx, string(audioRef))
	if err != nil {
		return "", fmt.Errorf("open the stored audio: %w", err)
	}
	defer func() { _ = stream.Close() }()

	path := filepath.Join(dir, "stored"+filepath.Ext(string(audioRef)))
	dst, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create the working copy: %w", err)
	}
	if _, err := io.Copy(dst, stream); err != nil {
		_ = dst.Close()
		return "", fmt.Errorf("write the working copy: %w", err)
	}
	if err := dst.Close(); err != nil {
		return "", fmt.Errorf("close the working copy: %w", err)
	}
	return path, nil
}

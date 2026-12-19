package downloadfromlibrary

import (
	"altune/api/download"
	"altune/api/library"
	"context"
)

type audioWriter struct{ store library.AudioStore }

func NewAudioWriter(store library.AudioStore) download.AudioWriter {
	if store == nil {
		return nil
	}
	return audioWriter{store: store}
}

func (w audioWriter) Exists(ctx context.Context, audioRef download.AudioRef) (bool, error) {
	return w.store.Exists(ctx, string(audioRef))
}

func (w audioWriter) Store(ctx context.Context, sourcePath string, audioRef download.AudioRef) error {
	return w.store.Store(ctx, sourcePath, string(audioRef))
}

func (w audioWriter) Delete(ctx context.Context, audioRef download.AudioRef) error {
	return w.store.Delete(ctx, string(audioRef))
}

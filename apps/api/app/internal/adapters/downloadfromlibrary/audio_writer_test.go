package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/library"
	"context"
	"errors"
	"slices"
	"testing"
)

type callRecordingStore struct {
	library.AudioStore
	calls []string
	err   error
}

func (s *callRecordingStore) Exists(_ context.Context, audioRef string) (bool, error) {
	s.calls = append(s.calls, "exists "+audioRef)
	return true, s.err
}

func (s *callRecordingStore) Store(_ context.Context, sourcePath, audioRef string) error {
	s.calls = append(s.calls, "store "+sourcePath+" as "+audioRef)
	return s.err
}

func (s *callRecordingStore) Delete(_ context.Context, audioRef string) error {
	s.calls = append(s.calls, "delete "+audioRef)
	return s.err
}

func TestAudioWriter_HandsEveryCallToTheLibrarysStoreAndReturnsItsAnswer(t *testing.T) {
	down := errors.New("object storage down")
	store := &callRecordingStore{err: down}
	writer := downloadfromlibrary.NewAudioWriter(store)

	exists, existsErr := writer.Exists(t.Context(), "u/a.mp3")
	storeErr := writer.Store(t.Context(), "/tmp/a.mp3", "u/a.mp3")
	deleteErr := writer.Delete(t.Context(), "u/a.mp3")

	if want := []string{"exists u/a.mp3", "store /tmp/a.mp3 as u/a.mp3", "delete u/a.mp3"}; !slices.Equal(store.calls, want) {
		t.Errorf("calls = %q, want %q", store.calls, want)
	}
	if !exists || !errors.Is(existsErr, down) || !errors.Is(storeErr, down) || !errors.Is(deleteErr, down) {
		t.Errorf("answers = %v, %v, %v, %v, want true and the store's own error each time", exists, existsErr, storeErr, deleteErr)
	}
}

func TestNewAudioWriter_WithNoStoreIsNoWriterSoDownloadStaysOff(t *testing.T) {
	if writer := downloadfromlibrary.NewAudioWriter(nil); writer != nil {
		t.Errorf("writer = %v, want nil", writer)
	}
}

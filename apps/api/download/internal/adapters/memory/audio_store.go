package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"context"
	"fmt"
	"os"
	"sync"
)

type AudioStore struct {
	mu    sync.Mutex
	files map[core.AudioRef][]byte
}

var _ ports.AudioWriter = (*AudioStore)(nil)

func NewAudioStore() *AudioStore { return &AudioStore{files: map[core.AudioRef][]byte{}} }

func (s *AudioStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.files[audioRef]
	return ok, nil
}

func (s *AudioStore) Store(_ context.Context, sourcePath string, audioRef core.AudioRef) error {
	content, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("read the file to store: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[audioRef] = content
	return nil
}

func (s *AudioStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.files, audioRef)
	return nil
}

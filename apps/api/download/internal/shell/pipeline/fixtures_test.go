package pipeline_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func writeFixture(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("write fixture %s: %w", path, err)
	}
	return nil
}

func readFixture(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read fixture %s: %w", path, err)
	}
	return data, nil
}

type resolver struct {
	identity core.ResolvedRecording
	err      error
	queries  []music.RecordingIdentity
}

func (r *resolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	r.queries = append(r.queries, q)
	return r.identity, r.err
}

func resolvedTo(mbid string) *resolver {
	return &resolver{identity: core.ResolvedRecording{MBID: core.MBID(mbid), MBIDs: []core.MBID{core.MBID(mbid)}}}
}

type identifier struct {
	mu    sync.Mutex
	match core.RecordingMatch
	err   error
	calls int
}

func (i *identifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.calls++
	return i.match, i.err
}

type storedAudio struct{}

func (storedAudio) Exists(context.Context, core.AudioRef) (bool, error) { return true, nil }

func (storedAudio) Store(context.Context, string, core.AudioRef) error { return nil }

func (storedAudio) Delete(context.Context, core.AudioRef) error { return nil }

func (storedAudio) CopyStored(_ context.Context, audioRef core.AudioRef, dir string) (string, error) {
	path := filepath.Join(dir, "stored"+filepath.Ext(string(audioRef)))
	return path, writeFixture(path, []byte("stored bytes"))
}

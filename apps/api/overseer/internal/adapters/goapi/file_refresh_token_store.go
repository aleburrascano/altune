package goapi

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofrs/flock"
)

type FileRefreshTokenStore struct {
	Path string
}

func (s FileRefreshTokenStore) Lock(ctx context.Context) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return nil, fmt.Errorf("goapi lock: %w", err)
	}
	fileLock := flock.New(s.Path + ".lock")
	locked, err := fileLock.TryLockContext(ctx, storeLockRetry)
	if err != nil {
		return nil, fmt.Errorf("goapi lock: %w", err)
	}
	if !locked {
		return nil, errStoreLockUnavailable
	}
	return func() { _ = fileLock.Unlock() }, nil
}

func (s FileRefreshTokenStore) Load() (string, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("goapi load: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}

func (s FileRefreshTokenStore) Save(token string) error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("goapi save: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".refresh_token-*")
	if err != nil {
		return fmt.Errorf("goapi save: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := writeTokenFile(tmp, token); err != nil {
		return err
	}
	if err := os.Rename(tmpName, s.Path); err != nil {
		return fmt.Errorf("goapi save token file: %w", err)
	}
	return nil
}

func writeTokenFile(f *os.File, token string) error {
	if err := f.Chmod(tokenFileMode); err != nil {
		_ = f.Close()
		return fmt.Errorf("goapi write token file: %w", err)
	}
	if _, err := f.WriteString(token); err != nil {
		_ = f.Close()
		return fmt.Errorf("goapi write token file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("goapi write token file: %w", err)
	}
	return nil
}

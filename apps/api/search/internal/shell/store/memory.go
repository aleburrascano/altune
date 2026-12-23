package store

import (
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"log/slog"
	"time"

	findcore "altune/api/search/internal/core/find"
)

var (
	ErrFactsRequired    = errors.New("search store: the facts store is required")
	ErrQueueRequired    = errors.New("search store: the queue is required")
	ErrLauncherRequired = errors.New("search store: a launcher is required")
	ErrClockRequired    = errors.New("search store: a clock is required")
	ErrLoggerRequired   = errors.New("search store: a logger is required")
	ErrTimeoutRequired  = errors.New("search store: the read and write timeouts must be positive")
)

type Launcher interface {
	LaunchWithin(parent context.Context, label string, budget time.Duration, fn func(ctx context.Context)) bool
}

type MemoryDeps struct {
	Facts        ports.StoreFacts
	Queue        ports.StoreQueue
	Launcher     Launcher
	Now          clock.Func
	Logger       *slog.Logger
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type Memory struct {
	d MemoryDeps
}

func NewMemory(d MemoryDeps) (*Memory, error) {
	return &Memory{d: d}, nil
}

func (m *Memory) Recall(ctx context.Context, copies findcore.Copies) (findcore.Copies, error) {
	return copies, nil
}

func (m *Memory) Remember(ctx context.Context, slate findcore.Slate) (findcore.Slate, error) {
	return slate, nil
}

type NoMemory struct{}

func (NoMemory) Recall(_ context.Context, copies findcore.Copies) (findcore.Copies, error) {
	return copies, nil
}

func (NoMemory) Remember(_ context.Context, slate findcore.Slate) (findcore.Slate, error) {
	return slate, nil
}

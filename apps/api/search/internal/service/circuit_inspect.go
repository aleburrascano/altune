package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/resilience"
	"time"
)

type CircuitSnapshot = resilience.CircuitSnapshot

func (cb *CircuitBreaker) Snapshot(provider domain.Provider) CircuitSnapshot {
	return cb.circuit(provider).Snapshot()
}

func (cb *CircuitBreaker) AdvanceClock(d time.Duration) {
	cb.skew.Add(int64(d))
}

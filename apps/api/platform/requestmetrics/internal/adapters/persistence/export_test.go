package persistence

import "time"

func WithCallTimeout(s *PostgresOutcomeStore, timeout time.Duration) *PostgresOutcomeStore {
	s.callTimeout = timeout
	return s
}

package nearmiss

import "time"

type Service struct {
	limit   int
	timeout time.Duration
	name    string
}

type Option func(*Service)

func WithLimit(limit int) Option {
	return func(s *Service) { s.limit = limit }
}

func WithTimeout(timeout time.Duration) Option {
	return func(s *Service) { s.timeout = timeout }
}

func WithName(name string, fallbacks ...string) Option {
	return func(s *Service) { s.name = name }
}

type Store interface{ Get() string }

func Describe(store Store, report func(string)) string {
	report(store.Get())
	return store.Get()
}

func Retry(do func() error) func() error {
	return do
}

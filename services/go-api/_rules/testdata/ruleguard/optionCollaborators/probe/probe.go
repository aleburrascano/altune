package probe

type Store interface{ Get() string }

type Service struct {
	store Store
}

type Option func(*Service)

func WithStore(store Store) Option {
	return func(s *Service) { s.store = store }
}

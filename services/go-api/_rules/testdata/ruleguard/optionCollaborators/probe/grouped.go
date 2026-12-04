package probe

func WithPair(a, b Store) Option {
	return func(s *Service) { s.store = a; _ = b }
}

func WithMixed(limit int, a, b Store) Option {
	return func(s *Service) { s.store = a; _ = b; _ = limit }
}

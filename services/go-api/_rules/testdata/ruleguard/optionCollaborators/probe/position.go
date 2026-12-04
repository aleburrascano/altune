package probe

func WithFourth(a, b, c int, store Store) Option {
	return func(s *Service) { s.store = store; _, _, _ = a, b, c }
}

func WithUnnamed(Store) Option {
	return func(s *Service) {}
}

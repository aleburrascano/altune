package nearmiss

func WithRange(low, high int) Option {
	return func(s *Service) { s.limit = high - low }
}

func WithAliases(limit int, aliases ...string) Option {
	return func(s *Service) { s.limit = limit + len(aliases) }
}

func WithFourthLimit(a, b, c int, d string) Option {
	return func(s *Service) { s.name = d; s.limit = a + b + c }
}

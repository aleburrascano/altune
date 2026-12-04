package probe

type Hooked struct {
	hooks []func()
}

func WithHooks(hooks ...func()) func(*Hooked) {
	return func(h *Hooked) { h.hooks = hooks }
}

func WithStores(limit int, stores ...Store) Option {
	return func(s *Service) { _ = limit; _ = stores }
}

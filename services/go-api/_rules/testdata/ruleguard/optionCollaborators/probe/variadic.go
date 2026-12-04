package probe

type Hooked struct {
	hooks []func()
}

func WithHooks(hooks ...func()) func(*Hooked) {
	return func(h *Hooked) { h.hooks = hooks }
}

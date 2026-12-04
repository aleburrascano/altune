package probe

type Plugged struct {
	store Store
}

type PluggedOption func(*Plugged)

func WithPlug(Store) PluggedOption {
	return func(p *Plugged) {}
}

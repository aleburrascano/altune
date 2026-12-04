package probe

type Wired struct {
	stores []Store
}

type WiredOption func(*Wired)

func WithAllStores(...Store) WiredOption {
	return func(w *Wired) {}
}

package errtest

type surfaced struct{ cause error }

func (s surfaced) Error() string { return s.cause.Error() }

func (s surfaced) Unwrap() error { return s.cause }

func Surface(err error) error {
	if err == nil {
		return nil
	}
	return surfaced{cause: err}
}

func SurfaceValue[T any](value T, err error) (T, error) {
	return value, Surface(err)
}

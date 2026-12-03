package probe

type Server struct {
	onClose func()
	retries int
}

func WithOnClose(onClose func()) func(*Server) {
	return func(s *Server) { s.onClose = onClose }
}

func WithRetries(retries int, onGiveUp func()) func(*Server) {
	return func(s *Server) { s.retries = retries }
}

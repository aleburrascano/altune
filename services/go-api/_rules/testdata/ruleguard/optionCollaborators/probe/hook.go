package probe

type Server struct {
	onClose func()
}

func WithOnClose(onClose func()) func(*Server) {
	return func(s *Server) { s.onClose = onClose }
}

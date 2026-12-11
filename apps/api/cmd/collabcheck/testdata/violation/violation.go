package violation

type Store interface{ Get() string }

type Service struct{ store Store }

func New(store Store) *Service { return &Service{store: store} }

func (s *Service) Run() bool { return s.store == nil }

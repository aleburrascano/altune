package nearmiss

type testStore interface{ Get() string }

type testService struct {
	store testStore
}

func withTestStore(store testStore) func(*testService) {
	return func(s *testService) { s.store = store }
}

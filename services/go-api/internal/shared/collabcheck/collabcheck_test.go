package collabcheck_test

import (
	"altune/go-api/internal/shared/collabcheck"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

const fixture = `package collab

type Store interface{ Get() string }

type Hook func()

type Empty interface{}

type Service struct {
	store    Store
	hook     Hook
	any      Empty
	err      error
	optional Store
	count    *int
}

func NewService(store Store, hook Hook) *Service {
	return &Service{store: store, hook: hook}
}

func (s *Service) Run() {
	if s.store == nil { // want ` + "`nil check on collaborator field store`" + `
		return
	}
	if nil != s.hook { // want ` + "`nil check on collaborator field hook`" + `
		s.hook()
	}
	if s.any == nil || s.err != nil || s.count == nil {
		return
	}
	if s.optional == nil {
		return
	}
}

func (s *Service) Attach(store Store) { s.optional = store }

func WithStore(store Store) func(*Service) { // want ` + "`option WithStore takes a collaborator`" + `
	return func(s *Service) { s.optional = store }
}

func (s *Service) WithHook(h Hook) *Service { // want ` + "`option WithHook takes a collaborator`" + `
	s.hook = h
	return s
}

func WithLimit(n int) func(*Service) { return func(*Service) {} }

func WithValue(v Empty) func(*Service) { return func(*Service) {} }

func Without(store Store) {}

func WithRetry(store Store, do func()) (string, error) { return "", nil }

type Bag struct{ Store Store }

func NewBag(store Store) Bag { return Bag{Store: store} }

func (b Bag) Valid() bool { return b.Store != nil }
`

const optionsFixture = `package collab

type XOption func(*Service)

func UseStore(store Store) XOption { // want "option UseStore takes a collaborator"
	return func(*Service) {}
}

func UseFetch(fetch func() ([]byte, error)) XOption { // want "option UseFetch takes a collaborator"
	return func(*Service) {}
}

func UseNamedResult(store Store) (option XOption) { // want "option UseNamedResult takes a collaborator"
	return func(*Service) {}
}

func UseMany(n int, stores ...Store) XOption { // want "option UseMany takes a collaborator"
	return func(*Service) {}
}

func UseAll(stores ...Store) func(*Service) { // want "option UseAll takes a collaborator"
	return func(*Service) {}
}

func UseUnnamed(Store) XOption { // want "option UseUnnamed takes a collaborator"
	return func(*Service) {}
}

func UsePair(a, b Store) XOption { // want "option UsePair takes a collaborator" "option UsePair takes a collaborator"
	return func(*Service) {}
}

func UseFifth(a int, b string, c bool, d float64, store Store) XOption { // want "option UseFifth takes a collaborator"
	return func(*Service) {}
}

func UsePlain(n int, name string, rest ...string) XOption {
	return func(*Service) {}
}

func UseTolerant(err error, v any) XOption {
	return func(*Service) {}
}

type Maker struct{ Make func(Store) XOption }

var Build func(Store) XOption

func Describe(store Store) string { return store.Get() }

func Wrap(store Store) func(int) { return func(int) {} }

func Mutate(store Store) func(*Service, int) { return func(*Service, int) {} }

func Each(do func()) {}

func Twice(store Store) (XOption, error) { return nil, nil }
`

const skippedTestFileFixture = `package collab

func withTestStore(store Store) func(*Service) { return func(*Service) {} }
`

const supportPackageFixture = `package optionstest

type Store interface{ Get() string }

type Service struct{}

type Option func(*Service)

func WithStore(store Store) Option { return func(*Service) {} }

func UseStore(store Store) Option { return func(*Service) {} }
`

func writePackage(t *testing.T, root, name string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, "src", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for file, source := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAnalyzer_FlagsOnlyConstructorSetCollaboratorsAndCollaboratorOptions(t *testing.T) {
	root := t.TempDir()
	writePackage(t, root, "collab", map[string]string{
		"collab.go":       fixture,
		"options.go":      optionsFixture,
		"skipped_test.go": skippedTestFileFixture,
	})
	writePackage(t, root, "optionstest", map[string]string{"options.go": supportPackageFixture})

	analysistest.Run(t, root, collabcheck.Analyzer, "collab", "optionstest")
}

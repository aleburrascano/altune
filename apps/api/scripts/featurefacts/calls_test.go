package main

import (
	"slices"
	"strings"
	"testing"
)

const moduleFiles = `package egress

import "net/http"

type Policy struct{}

func NewClient(name string, policy Policy, transport http.RoundTripper) (*http.Client, error) {
	return &http.Client{Transport: transport}, nil
}

func MustNewClient(name string, policy Policy, transport http.RoundTripper) *http.Client {
	client, _ := NewClient(name, policy, transport)
	return client
}
`

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module example.com/api\n\ngo 1.22\n",
		"platform/outbound/internal/adapters/egress/egress.go": moduleFiles,
		"platform/outbound/outbound.go": `package outbound

import "example.com/api/platform/outbound/internal/adapters/egress"

type Policy = egress.Policy

var MustNewClient = egress.MustNewClient

var NewClient = egress.NewClient
`,
		"shared/expiringcache/expiringcache.go": `package expiringcache

import "time"

type Memo[K comparable, V any] struct{}

func New[K comparable, V any](name string, ttl time.Duration) *Memo[K, V] { return &Memo[K, V]{} }

func NewKeyed[K comparable, V any](ttl time.Duration) *Memo[K, V] { return &Memo[K, V]{} }
`,
	})
	writeFiles(t, dir, files)
	return dir
}

const appHeader = `package app

import (
	"net/http"
	"time"

	eg "example.com/api/platform/outbound/internal/adapters/egress"
	"example.com/api/platform/outbound"
	"example.com/api/shared/expiringcache"
)

var _ = time.Second
var _ = http.StatusOK
var (
	_ eg.Policy
	_ = outbound.NewClient
	_ = expiringcache.NewKeyed[string, int]
)
`

func appBody(body string) map[string]string {
	return map[string]string{"platform/outbound/app/app.go": appHeader + body}
}

func TestNamedCalls_ReadsClientAndCacheNamesByType(t *testing.T) {
	const jwks = "jwks"
	dir := writeModule(t, appBody(`
const jwksName = "`+jwks+`"
const prefix = "over"
const seer = prefix + "seer"

type deps struct {
	NewClient func(name string, policy outbound.Policy, transport http.RoundTripper) *http.Client
}

func f(d deps, newClient func(string, outbound.Policy, http.RoundTripper) *http.Client) {
	_ = outbound.MustNewClient("provider-calls", outbound.Policy{}, nil)
	_, _ = outbound.NewClient(jwksName, outbound.Policy{}, nil)
	_, _ = eg.NewClient(seer, eg.Policy{}, nil)
	_ = d.NewClient("acoustid", outbound.Policy{}, nil)
	_ = newClient("innertube", outbound.Policy{}, nil)
	_ = expiringcache.New[string, int]("results", time.Second)
	_ = expiringcache.New[string, int]("results", time.Second)
	_ = expiringcache.NewKeyed[string, int](time.Second)
}

func smtpLike(host string, port int) {}

func g() {
	smtpLike("not-a-client", 1)
	newClientNamedLikeOne("lookalike", 1)
}

func newClientNamedLikeOne(name string, n int) {}
`))
	writeFiles(t, dir, map[string]string{"platform/outbound/app/app_test.go": "package app\n\nimport \"example.com/api/platform/outbound\"\n\nfunc h() { _ = outbound.MustNewClient(\"in-a-test\", outbound.Policy{}, nil) }\n"})

	clients, caches, err := namedCalls(t.Context(), dir)
	if err != nil {
		t.Fatalf("namedCalls: %v", err)
	}
	if want := []string{"acoustid", "innertube", "jwks", "overseer", "provider-calls"}; !slices.Equal(clients, want) {
		t.Errorf("clients = %v, want %v", clients, want)
	}
	if want := []string{"results"}; !slices.Equal(caches, want) {
		t.Errorf("caches = %v, want %v", caches, want)
	}
}

func TestNamedCalls_FailsOnANameThatIsNotAConstantString(t *testing.T) {
	cases := map[string]string{
		"client from a variable":         "name := time.Now().String()\n\t_ = outbound.MustNewClient(name, outbound.Policy{}, nil)",
		"client with empty name":         `_ = outbound.MustNewClient("", outbound.Policy{}, nil)`,
		"cache from a variable":          "name := time.Now().String()\n\t_ = expiringcache.New[string, int](name, time.Second)",
		"client through a func value":    "make := outbound.MustNewClient\n\tname := time.Now().String()\n\t_ = make(name, outbound.Policy{}, nil)",
		"a wrapper that is not a client": "wrap := func(name string) { _ = outbound.MustNewClient(name, outbound.Policy{}, nil) }\n\twrap(\"x\")",
	}
	for label, body := range cases {
		t.Run(label, func(t *testing.T) {
			dir := writeModule(t, appBody("\nfunc f() {\n\t"+body+"\n}\n"))

			_, _, err := namedCalls(t.Context(), dir)

			if err == nil || !strings.Contains(err.Error(), "platform/outbound/app/app.go:") || !strings.Contains(err.Error(), "constant string") {
				t.Errorf("err = %v, want it to name the file and the constant string rule", err)
			}
		})
	}
}

func TestNamedCalls_FailsOnCodeThatDoesNotTypeCheck(t *testing.T) {
	dir := writeModule(t, appBody("\nfunc f() { undefined() }\n"))

	if _, _, err := namedCalls(t.Context(), dir); err == nil {
		t.Error("err = nil, want the type error, so a name is never read from a half-checked tree")
	}
}

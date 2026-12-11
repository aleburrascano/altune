package main

import (
	"slices"
	"strings"
	"testing"
)

func TestNamedCalls_ReadsClientAndCacheNames(t *testing.T) {
	sources := writeTree(t, map[string]string{
		"a/a.go": `package a

func f() {
	_ = outbound.MustNewClient("provider-calls", 1, nil)
	_, _ = outbound.NewCappedClient("jwks", 1, nil, 5)
	_, _ = egress.NewClient("tool", 1, nil)
	_ = d.NewClient("acoustid", 1, nil)
	_ = newClient("innertube", 1, nil)
	_ = expiringcache.New[string, int]("results", 1, 2, now)
	_ = expiringcache.New[string, int]("results", 1, 2, now)
}
`,
		"a/other.go": `package a

func g() {
	_ = sharedRedis.NewClient(ctx, url, 5)
	_, _ = smtp.NewClient(conn, host)
	_ = expiringcache.NewKeyed[string, int](1, 2, now)
}
`,
		"a/a_test.go": `package a

func h() { _ = outbound.MustNewClient("in-a-test", 1, nil) }
`,
	})

	clients, caches, err := namedCalls(sources)
	if err != nil {
		t.Fatalf("namedCalls: %v", err)
	}
	if want := []string{"acoustid", "innertube", "jwks", "provider-calls", "tool"}; !slices.Equal(clients, want) {
		t.Errorf("clients = %v, want %v", clients, want)
	}
	if want := []string{"results"}; !slices.Equal(caches, want) {
		t.Errorf("caches = %v, want %v", caches, want)
	}
}

func TestNamedCalls_FailsOnANameThatIsNotALiteral(t *testing.T) {
	cases := map[string]string{
		"client from a variable": `outbound.MustNewClient(name, 1, nil)`,
		"client from a constant": `egress.NewClient(clientName, 1, nil)`,
		"client with empty name": `outbound.MustNewClient("", 1, nil)`,
		"cache from a variable":  `expiringcache.New[string, int](name, 1, 2, now)`,
	}
	for label, call := range cases {
		t.Run(label, func(t *testing.T) {
			sources := writeTree(t, map[string]string{"a/a.go": "package a\n\nfunc f() {\n\t_ = " + call + "\n}\n"})

			_, _, err := namedCalls(sources)

			if err == nil || !strings.Contains(err.Error(), "a/a.go:4") || !strings.Contains(err.Error(), "string literal") {
				t.Errorf("err = %v, want it to name a/a.go:4 and the string literal rule", err)
			}
		})
	}
}

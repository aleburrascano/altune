package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"time"
)

const usage = "usage: go run ./scripts/featurefacts [<go-api dir>]\n  prints one JSON document of what the Go code holds: tables with their owner module (from lintarch), jobs, outbound client names, cache names, config keys (names only, never values) and the SSE event types with the packages that publish them, and exits 2 when a client or cache name is not a non-empty constant string; a client is any call of a function whose parameters start with a string name and an egress Policy, a cache any call of expiringcache.New, found by type, not by name"

const lintarchTimeout = 2 * time.Minute

type facts struct {
	Tables   []table  `json:"tables"`
	Jobs     []string `json:"jobs"`
	Outbound []string `json:"outbound"`
	Caches   []string `json:"caches"`
	Config   []key    `json:"config"`
	SSE      []stream `json:"sse"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func say(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	root := "."
	switch {
	case len(args) > 1, len(args) == 1 && strings.HasPrefix(args[0], "-"):
		say(stderr, "%s\n", usage)
		return 2
	case len(args) == 1:
		root = args[0]
	}
	out, err := collect(ctx, root)
	if err != nil {
		say(stderr, "featurefacts: %v\n", err)
		return 2
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		say(stderr, "featurefacts: write the document: %v\n", err)
		return 2
	}
	return 0
}

func collect(ctx context.Context, root string) (facts, error) {
	sources, err := load(root)
	if err != nil {
		return facts{}, err
	}
	tables, err := readTables(ctx, root)
	if err != nil {
		return facts{}, err
	}
	clients, caches, err := namedCalls(ctx, root)
	if err != nil {
		return facts{}, err
	}
	keys, err := configKeys(sources)
	if err != nil {
		return facts{}, err
	}
	return facts{
		Tables:   tables,
		Jobs:     jobNames(sources),
		Outbound: clients,
		Caches:   caches,
		Config:   keys,
		SSE:      streams(sources),
	}, nil
}

func sortedSet(set map[string]bool) []string {
	items := make([]string, 0, len(set))
	for item := range set {
		items = append(items, item)
	}
	sort.Strings(items)
	return items
}

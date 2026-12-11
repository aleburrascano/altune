package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type table struct {
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

func readTables(ctx context.Context, root string) ([]table, error) {
	ctx, cancel := context.WithTimeout(ctx, lintarchTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/lintarch", "--tables", ".")
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("list the tables through lintarch: %w", err)
	}
	return parseTables(out.String())
}

func parseTables(text string) ([]table, error) {
	tables := []table{}
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if line == "" {
			continue
		}
		name, owner, found := strings.Cut(line, " ")
		if !found || name == "" {
			return nil, fmt.Errorf("lintarch printed %q, want a table, a space and its owner", line)
		}
		tables = append(tables, table{Name: name, Owner: owner})
	}
	return tables, nil
}

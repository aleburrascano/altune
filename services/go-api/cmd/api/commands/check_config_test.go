package commands_test

import (
	"altune/go-api/cmd/api/commands"
	"altune/go-api/internal/shared/config"
	"bytes"
	"strings"
	"testing"
)

func TestRunCheckConfigPassesOutsideDevelopment(t *testing.T) {
	for _, env := range []string{"production", "staging"} {
		t.Run(env, func(t *testing.T) {
			var out bytes.Buffer
			if err := commands.RunCheckConfig(&config.Config{Env: env}, &out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if want := "config ok: ENV=" + env + "\n"; out.String() != want {
				t.Fatalf("output = %q, want %q", out.String(), want)
			}
		})
	}
}

func TestRunCheckConfigRefusesDevelopment(t *testing.T) {
	var out bytes.Buffer
	err := commands.RunCheckConfig(&config.Config{Env: "development"}, &out)
	if err == nil || !strings.Contains(err.Error(), "did not run") {
		t.Fatalf("error = %v, want one saying the production rules did not run", err)
	}
	if out.Len() != 0 {
		t.Fatalf("a refused check printed %q", out.String())
	}
}

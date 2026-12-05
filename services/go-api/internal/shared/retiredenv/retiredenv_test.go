package retiredenv_test

import (
	"altune/go-api/internal/shared/retiredenv"
	"strings"
	"testing"
)

func lookupFrom(present ...string) func(string) (string, bool) {
	set := map[string]bool{}
	for _, k := range present {
		set[k] = true
	}
	return func(k string) (string, bool) { return "", set[k] }
}

func TestCheck_NamesEachRetiredKeyAndWhatReplacedIt(t *testing.T) {
	tests := []struct{ old, want string }{
		{"SUPABASE_PROJECT_URL", "AUTH_URL"},
		{"SUPABASE_JWT_JWKS_URL", "AUTH_JWKS_URL"},
		{"SUPABASE_JWT_AUD", "AUTH_JWT_AUD"},
		{"OVERSEER_SUPABASE_URL", "OVERSEER_AUTH_URL"},
		{"OVERSEER_SUPABASE_JWKS_URL", "OVERSEER_AUTH_JWKS_URL"},
		{"OVERSEER_SUPABASE_ANON_KEY", "remove it"},
		{"OVERSEER_SUPABASE_JWT_SECRET", "remove it"},
	}
	for _, tt := range tests {
		t.Run(tt.old, func(t *testing.T) {
			err := retiredenv.Check(lookupFrom(tt.old))
			if err == nil {
				t.Fatalf("Check with %s set = nil, want an error", tt.old)
			}
			for _, want := range []string{tt.old, tt.want} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
		})
	}
}

func TestCheck_NoRetiredKeysPasses(t *testing.T) {
	if err := retiredenv.Check(lookupFrom("AUTH_URL", "DATABASE_URL")); err != nil {
		t.Fatalf("Check = %v, want nil", err)
	}
}

func TestCheck_ReportsEveryStaleKeyAtOnce(t *testing.T) {
	err := retiredenv.Check(lookupFrom("SUPABASE_PROJECT_URL", "OVERSEER_SUPABASE_ANON_KEY"))
	if err == nil {
		t.Fatal("Check = nil, want an error")
	}
	for _, want := range []string{"SUPABASE_PROJECT_URL", "AUTH_URL", "OVERSEER_SUPABASE_ANON_KEY"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
}

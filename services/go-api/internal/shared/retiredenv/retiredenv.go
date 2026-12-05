package retiredenv

import (
	"fmt"
	"strings"
)

type retiredKey struct {
	name        string
	replacement string
}

var retiredKeys = []retiredKey{
	{"SUPABASE_PROJECT_URL", "AUTH_URL"},
	{"SUPABASE_JWT_JWKS_URL", "AUTH_JWKS_URL"},
	{"SUPABASE_JWT_AUD", "AUTH_JWT_AUD"},
	{"OVERSEER_SUPABASE_URL", "OVERSEER_AUTH_URL"},
	{"OVERSEER_SUPABASE_JWKS_URL", "OVERSEER_AUTH_JWKS_URL"},
	{"OVERSEER_SUPABASE_ANON_KEY", ""},
	{"OVERSEER_SUPABASE_JWT_SECRET", ""},
}

func Check(lookup func(string) (string, bool)) error {
	var problems []string
	for _, k := range retiredKeys {
		if _, set := lookup(k.name); !set {
			continue
		}
		if k.replacement == "" {
			problems = append(problems, fmt.Sprintf("%s is no longer used; remove it", k.name))
			continue
		}
		problems = append(problems, fmt.Sprintf("%s was renamed to %s", k.name, k.replacement))
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("stale environment keys: %s", strings.Join(problems, "; "))
}

package schema

import (
	"fmt"
)

type fieldRule struct {
	broken  func(field Field, match Match) bool
	problem string
}

var fieldRules = []fieldRule{
	{func(f Field, m Match) bool { return len(f.Seen) == 0 && !m.Read }, "neither the reference nor a live probe shows it any more"},
	{func(f Field, m Match) bool { return f.Read != m.Read || f.ByKey != m.ByKey }, "the read flag disagrees with the adapter (run: go test ./cmd/providerschema -update-schema)"},
	{func(f Field, _ Match) bool { return len(f.Seen) == 0 && f.Absent == "" }, "the adapter decodes it but this response never sends it, so write an absent reason or stop decoding it"},
	{func(f Field, _ Match) bool { return len(f.Seen) > 0 && f.Absent != "" }, "the response sends it now, so drop its absent reason"},
	{func(f Field, m Match) bool { return !m.Read && f.Unused == "" }, "the adapter does not read it and no unused reason is written"},
	{func(f Field, m Match) bool { return m.Read && !m.ByKey && f.Unused != "" }, "the adapter reads it, so drop its unused reason"},
}

func fieldProblems(entity string, field Field, match Match) []string {
	for _, rule := range fieldRules {
		if rule.broken(field, match) {
			return []string{fmt.Sprintf("%s.%s: %s", entity, field.Path, rule.problem)}
		}
	}
	return nil
}

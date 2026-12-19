package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"testing"
)

func AudioSourceContract(t *testing.T, source ports.AudioSource, answered core.FindRequest) {
	t.Helper()
	found, err := source.Find(t.Context(), answered)
	if err != nil || len(found) == 0 {
		t.Fatalf("Find = %+v, %v, want a request this source answers", found, err)
	}
	for _, c := range found {
		if c.URL == "" || c.SourceKey == "" {
			t.Errorf("candidate = %+v, want a URL and a source key: the registry drops a candidate with no key", c)
		}
	}
}

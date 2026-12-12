package ids_test

import (
	"altune/api/shared/ids"
	"testing"

	"github.com/google/uuid"
)

func TestDerivedIsStableAndDistinct(t *testing.T) {
	first := ids.Derived("track", "grade_written", "ref")
	if first != ids.Derived("track", "grade_written", "ref") {
		t.Errorf("the same parts gave two ids")
	}
	if _, err := uuid.Parse(first); err != nil {
		t.Errorf("%q is not a UUID: %v", first, err)
	}
	for _, other := range [][]string{{"track", "grade_written", "ref2"}, {"track2", "grade_written", "ref"}, {"track", "version_checked", "ref"}} {
		if ids.Derived(other...) == first {
			t.Errorf("parts %v collide with the first id", other)
		}
	}
}

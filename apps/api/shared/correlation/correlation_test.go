package correlation_test

import (
	"altune/api/shared/correlation"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParseAcceptsEveryIDAClientHasEverSent(t *testing.T) {
	cases := map[string]string{
		"the 8-hex id the server used to mint": "3fa85f64",
		"the 16-hex id Expo sends":             "0123456789abcdef",
		"a UUID":                               "3fa85f64-5717-4562-b3fc-2c963f66afa6",
		"an upper-case UUID":                   "3FA85F64-5717-4562-B3FC-2C963F66AFA6",
		"a hand-named id":                      "corr-1",
		"an underscore":                        "probe_7",
		"the longest allowed":                  strings.Repeat("a", correlation.MaxLen),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			id, err := correlation.Parse(raw)
			if err != nil {
				t.Fatalf("Parse(%q) = %v, want accepted", raw, err)
			}
			if id.String() != raw {
				t.Errorf("Parse(%q) = %q, want it unchanged", raw, id)
			}
		})
	}
}

func TestParseRefusesWhatCouldForgeALogLine(t *testing.T) {
	cases := map[string]string{
		"empty":             "",
		"one over the max":  strings.Repeat("a", correlation.MaxLen+1),
		"a space":           "a b",
		"a newline":         "abc\nlevel=ERROR",
		"a carriage return": "abc\r",
		"a NUL":             "abc\x00",
		"a colon":           "a:b",
		"an equals sign":    "a=b",
		"a quote":           `a"b`,
		"non-ASCII":         "idé",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			id, err := correlation.Parse(raw)
			if !errors.Is(err, correlation.ErrInvalid) {
				t.Fatalf("Parse(%q) error = %v, want ErrInvalid", raw, err)
			}
			if !id.IsZero() {
				t.Errorf("Parse(%q) = %q, want the zero id on refusal", raw, id)
			}
		})
	}
}

func TestLenientDropsWhatParseRefuses(t *testing.T) {
	if got := correlation.Lenient("abc\n"); !got.IsZero() {
		t.Errorf("Lenient of a malformed id = %q, want none", got)
	}
	if got := correlation.Lenient("c0ffee01"); got != "c0ffee01" {
		t.Errorf("Lenient of a well-formed id = %q, want it kept", got)
	}
}

func TestNewMintsADistinctUUIDThatParses(t *testing.T) {
	first, second := correlation.New(), correlation.New()
	if first == second {
		t.Fatalf("two minted ids are equal: %q", first)
	}
	if _, err := uuid.Parse(first.String()); err != nil {
		t.Errorf("minted id %q is not a UUID: %v", first, err)
	}
	if _, err := correlation.Parse(first.String()); err != nil {
		t.Errorf("minted id %q does not pass its own parser: %v", first, err)
	}
}

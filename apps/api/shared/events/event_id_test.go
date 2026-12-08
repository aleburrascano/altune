package events_test

import (
	"altune/api/shared/events"
	"testing"
)

func TestParseEventID(t *testing.T) {
	cases := []struct {
		raw    string
		want   uint64
		wantOK bool
	}{
		{"0", 0, true},
		{"42", 42, true},
		{"18446744073709551615", 18446744073709551615, true},
		{"", 0, false},
		{"-1", 0, false},
		{"1.5", 0, false},
		{" 1", 0, false},
		{"18446744073709551616", 0, false},
	}
	for _, tc := range cases {
		got, err := events.ParseEventID(tc.raw)
		if (err == nil) != tc.wantOK || got != tc.want {
			t.Errorf("ParseEventID(%q) = %d, %v; want %d, ok=%v", tc.raw, got, err, tc.want, tc.wantOK)
		}
	}
}

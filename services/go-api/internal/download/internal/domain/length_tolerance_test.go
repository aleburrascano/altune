package domain_test

import (
	"altune/go-api/internal/download/internal/domain"
	"math"
	"slices"
	"testing"
)

func TestLengthTolerance_AnUnknownLengthNeverAgrees(t *testing.T) {
	profiles := []struct {
		name    string
		profile domain.LengthMargin
	}{
		{"tight", domain.LengthTight},
		{"loose", domain.LengthLoose},
	}
	for _, p := range profiles {
		for _, pair := range [][2]float64{{10, 0}, {0, 10}, {0, 0}, {10, -1}} {
			if p.profile.Agrees(pair[0], pair[1]) {
				t.Errorf("%s: Agrees(%v, %v) = true, want false: an unknown length is never a match", p.name, pair[0], pair[1])
			}
		}
	}
}

func TestLengthTolerance_NamedProfilesKeepTodaysWindows(t *testing.T) {
	tests := []struct {
		name          string
		profile       domain.LengthMargin
		expected      float64
		wantAllowance float64
		agrees        []float64
		disagrees     []float64
	}{
		{"tight", domain.LengthTight, 300, 2, []float64{298, 302}, []float64{297.9, 302.1}},
		{"loose flat", domain.LengthLoose, 100, 15, []float64{85, 115}, []float64{84.9, 115.1}},
		{"loose fraction", domain.LengthLoose, 400, 28, []float64{372, 428}, []float64{371.9, 428.1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.profile.Allowance(tt.expected); math.Abs(got-tt.wantAllowance) > 1e-9 {
				t.Errorf("Allowance(%v) = %v, want %v", tt.expected, got, tt.wantAllowance)
			}
			if got := agreeing(tt.profile, tt.expected, slices.Concat(tt.agrees, tt.disagrees)); !slices.Equal(got, tt.agrees) {
				t.Errorf("Agrees(%v, _) held for %v, want exactly %v", tt.expected, got, tt.agrees)
			}
		})
	}
}

func agreeing(profile domain.LengthMargin, expected float64, actuals []float64) []float64 {
	var agreed []float64
	for _, a := range actuals {
		if profile.Agrees(expected, a) {
			agreed = append(agreed, a)
		}
	}
	return agreed
}

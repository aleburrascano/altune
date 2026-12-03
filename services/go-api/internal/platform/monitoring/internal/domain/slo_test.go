package domain_test

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBurnTargetsMatchTheRegisterFile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "..", ".claude", "slos.tsv"))
	if err != nil {
		t.Fatalf("reading the SLO register: %v", err)
	}
	targets := map[string]float64{}
	for _, row := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		cols := strings.Split(row, "\t")
		if len(cols) < 4 {
			t.Fatalf("register row has %d columns, want at least 4: %q", len(cols), row)
		}
		target, err := strconv.ParseFloat(strings.TrimSuffix(cols[3], "%"), 64)
		if err != nil {
			t.Fatalf("register target %q: %v", cols[3], err)
		}
		targets[cols[0]+"/"+cols[1]] = target / 100
	}

	for _, slo := range []domain.SLO{domain.SearchAvailabilitySLO, domain.PlayAvailabilitySLO, domain.SignInAvailabilitySLO} {
		want, ok := targets[slo.Journey+"/"+slo.Kind]
		if !ok {
			t.Errorf("%s/%s has a burn alert but no register row", slo.Journey, slo.Kind)
			continue
		}
		if want != slo.Target {
			t.Errorf("%s/%s burns against %v, the register says %v", slo.Journey, slo.Kind, slo.Target, want)
		}
	}
}

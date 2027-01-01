package commands_test

import (
	"altune/api/cmd/api/commands"
	"altune/api/shared/config"
	"strings"
	"testing"
	"time"
)

func TestRunSearchCatalogLoad_RefusesATimeoutThatIsNotPositiveBeforeOpeningAnything(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		err := commands.RunSearchCatalogLoad(&config.Config{}, commands.SearchCatalogLoadRequest{Timeout: timeout})

		if err == nil || !strings.Contains(err.Error(), "-timeout must be positive") {
			t.Errorf("timeout %s: err = %v, want the -timeout refusal", timeout, err)
		}
	}
}

package contracttest_test

import "testing"

func TestNoHTMLTemplateInDomainOrService(t *testing.T) {
	pkgs := []string{
		"altune/go-api/internal/overseer/internal/domain",
		"altune/go-api/internal/overseer/internal/service",
	}

	for _, pkg := range pkgs {
		for _, dep := range deps(t, pkg) {
			if dep == "html/template" {
				t.Errorf("%s imports html/template; the contract is JSON-only (React escapes on render)", pkg)
			}
		}
	}
}

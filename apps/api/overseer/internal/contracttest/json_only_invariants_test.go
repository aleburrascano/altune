package contracttest_test

import "testing"

func TestNoHTMLTemplateInDomainOrService(t *testing.T) {
	pkgs := []string{
		"altune/api/overseer/internal/domain",
		"altune/api/overseer/internal/service",
	}

	for _, pkg := range pkgs {
		for _, dep := range deps(t, pkg) {
			if dep == "html/template" {
				t.Errorf("%s imports html/template; the contract is JSON-only (React escapes on render)", pkg)
			}
		}
	}
}

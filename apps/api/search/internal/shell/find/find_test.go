package find_test

import (
	shellfind "altune/api/search/internal/shell/find"
	"errors"
	"testing"
)

func TestNew_RefusesAMissingCatalog(t *testing.T) {
	_, err := shellfind.New(nil)

	if !errors.Is(err, shellfind.ErrCatalogRequired) {
		t.Errorf("New(nil) error = %v, want ErrCatalogRequired", err)
	}
}

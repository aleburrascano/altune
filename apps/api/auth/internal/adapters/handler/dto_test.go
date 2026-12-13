package handler_test

import (
	"altune/api/auth/internal/domain"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

const openAPISpecPath = "../../../../openapi.json"

func TestIdentityBody_TheSpecDoesNotRequireTheFieldsNoNewClientNeeds(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(openAPISpecPath)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Required   []string                   `json:"required"`
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	identity := doc.Components.Schemas["IdentityBody"]

	for _, field := range []string{"identity_id", "user_id", "identity_data", "created_at", "updated_at"} {
		if _, declared := identity.Properties[field]; !declared || slices.Contains(identity.Required, field) {
			t.Errorf("IdentityBody %s: declared=%v, required=%v; want declared and optional", field, declared, identity.Required)
		}
	}
	if !slices.Contains(identity.Required, "last_sign_in_at") {
		t.Errorf("IdentityBody required = %v, want last_sign_in_at kept required until released builds age out", identity.Required)
	}
}

func TestKind_TheWireEnumListsExactlyTheCatalogKinds(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(openAPISpecPath)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Enum []string `json:"enum"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	var catalog []string
	for _, kind := range domain.Kinds() {
		catalog = append(catalog, kind.String())
	}
	wire := slices.Clone(doc.Components.Schemas["Kind"].Enum)
	slices.Sort(catalog)
	slices.Sort(wire)

	if len(catalog) == 0 || !slices.Equal(wire, catalog) {
		t.Errorf("the Kind enum of the spec lists %v, the catalog has %v: change the Kind consts in dto.go and spec/errors/codes.json together", wire, catalog)
	}
}

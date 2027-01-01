package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/core"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestProviderLink_SendsBothSpellingsWithEqualValues(t *testing.T) {
	link := handler.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "fJ9rUzIMcZQ", URL: "https://music.youtube.com/watch?v=fJ9rUzIMcZQ"}
	raw, err := json.Marshal(link)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]string
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire) != 6 {
		t.Fatalf("keys = %v, want the three snake case and the three Go-named keys", wire)
	}
	for current, legacy := range map[string]string{"provider": "Provider", "external_id": "ExternalID", "url": "URL"} {
		if wire[current] == "" || wire[current] != wire[legacy] {
			t.Errorf("%s = %q, %s = %q, want equal and non-empty", current, wire[current], legacy, wire[legacy])
		}
	}
}

func documentedPayloadKinds(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "openapi.json"))
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				Payload struct {
					Properties map[string]struct {
						Type string `json:"type"`
					} `json:"properties"`
				} `json:"EventPayloadDTO"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse the spec: %v", err)
	}
	kinds := map[string]string{}
	for key, prop := range spec.Components.Schemas.Payload.Properties {
		kinds[key] = prop.Type
	}
	return kinds
}

func TestSpecPayload_TheServerAcceptsEachDocumentedKeyOnlyAsItsDocumentedKind(t *testing.T) {
	documented := documentedPayloadKinds(t)
	if len(documented) == 0 {
		t.Fatal("the spec documents no payload key")
	}
	values := map[string]any{"string": "x", "number": 1, "boolean": true, "null": nil}
	for key, kind := range documented {
		var accepted []string
		for name, value := range values {
			rec := postEvent(t, newSearchPaths(t), map[string]any{"type": "play", "event_id": mobileOutboxEventID, "payload": map[string]any{key: value}})
			if rec.Code == http.StatusNoContent {
				accepted = append(accepted, name)
			}
		}
		sort.Strings(accepted)
		if len(accepted) != 1 || accepted[0] != kind {
			t.Errorf("payload key %s: the spec says %q, the server accepts %v", key, kind, accepted)
		}
	}
}

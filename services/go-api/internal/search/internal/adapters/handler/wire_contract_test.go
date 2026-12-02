package handler_test

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/jsoncontract"
	"encoding/json"
	"net/http"
	"sort"
	"testing"
)

func interactionTypeNames(accept func(domain.InteractionType) bool) []string {
	var names []string
	for e := domain.InteractionType(1); e < 128; e++ {
		if e.String() != "unknown" && accept(e) {
			names = append(names, e.String())
		}
	}
	sort.Strings(names)
	return names
}

func marshalWire(t *testing.T, v any) []byte {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return out
}

func TestWire_DiscoveryEventTypes(t *testing.T) {
	all := interactionTypeNames(func(domain.InteractionType) bool { return true })
	submittable := interactionTypeNames(domain.InteractionType.ClientSubmittable)

	jsoncontract.AssertWireExact(t, "search_event_types", marshalWire(t, all))
	jsoncontract.AssertWireExact(t, "search_event_types_client_submittable", marshalWire(t, submittable))
}

func TestWire_DiscoveryEventPayloadTypes(t *testing.T) {
	keys := []string{
		domain.PayloadKeySessionId, domain.PayloadKeyResultSignature,
		domain.PayloadKeyDwellMs, domain.PayloadKeyTailNoiseTop5, domain.PayloadKeyZeroResult,
	}
	values := map[string]any{"string": "x", "number": 1, "boolean": true, "null": nil}
	accepted := map[string][]string{}
	for _, key := range keys {
		accepted[key] = []string{}
		for kind, value := range values {
			router := buildEventRouter(t, &recordingEventStore{})
			body := map[string]any{"type": "play", "payload": map[string]any{key: value}}
			rec := discServe(t, router, http.MethodPost, "/discovery/events", discJsonBody(t, body))
			if rec.Code == http.StatusNoContent {
				accepted[key] = append(accepted[key], kind)
			}
		}
		sort.Strings(accepted[key])
	}

	jsoncontract.AssertWireExact(t, "search_event_payload_types", marshalWire(t, accepted))
}

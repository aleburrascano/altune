package memory

import (
	"altune/go-api/internal/search/internal/domain"
	"encoding/json"
	"fmt"
)

func Payload(fields map[string]any) domain.EventPayload {
	out := make(domain.EventPayload, len(fields))
	for key, value := range fields {
		raw, err := json.Marshal(value)
		if err != nil {
			panic(fmt.Sprintf("memory.Payload: %q is not JSON: %v", key, err))
		}
		out[key] = raw
	}
	return out
}

func DecodedPayload(payload domain.EventPayload) map[string]any {
	out := make(map[string]any, len(payload))
	for key, raw := range payload {
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			panic(fmt.Sprintf("memory.DecodedPayload: %q is not JSON: %v", key, err))
		}
		out[key] = value
	}
	return out
}

package memory

import (
	eventcore "altune/api/search/internal/core/event"
	"encoding/json"
	"fmt"
)

func Payload(fields map[string]any) eventcore.EventPayload {
	out := make(eventcore.EventPayload, len(fields))
	for key, value := range fields {
		raw, err := json.Marshal(value)
		if err != nil {
			panic(fmt.Sprintf("memory.Payload: %q is not JSON: %v", key, err))
		}
		out[key] = raw
	}
	return out
}

func DecodedPayload(payload eventcore.EventPayload) map[string]any {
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

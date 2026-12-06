package telemetry

import (
	"encoding/json"
	"strings"
)

const actionKey = "action"

var renamedActionPrefixes = [...]struct{ old, current string }{
	{"detail.", "search.detail."},
	{"discover.", "search."},
	{"acquisition.", "download."},
	{"playlists.", "library.playlists."},
}

func currentAction(action string) string {
	for _, p := range renamedActionPrefixes {
		if rest, ok := strings.CutPrefix(action, p.old); ok {
			return p.current + rest
		}
	}
	return action
}

func CurrentPayload(payload map[string]json.RawMessage) map[string]json.RawMessage {
	raw, present := payload[actionKey]
	if !present {
		return payload
	}
	var action string
	if json.Unmarshal(raw, &action) != nil {
		return payload
	}
	current := currentAction(action)
	if current == action {
		return payload
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return payload
	}
	out := make(map[string]json.RawMessage, len(payload))
	for k, v := range payload {
		out[k] = v
	}
	out[actionKey] = encoded
	return out
}

package telemetry

import (
	"encoding/json"
	"maps"
	"strings"
)

var renamedKeys = [...]string{"action", "surface"}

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

func currentValue(raw json.RawMessage) (json.RawMessage, bool) {
	var name string
	if json.Unmarshal(raw, &name) != nil {
		return nil, false
	}
	current := currentAction(name)
	if current == name {
		return nil, false
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return nil, false
	}
	return encoded, true
}

func CurrentPayload(payload map[string]json.RawMessage) map[string]json.RawMessage {
	out := payload
	cloned := false
	for _, key := range renamedKeys {
		encoded, renamed := currentValue(payload[key])
		if !renamed {
			continue
		}
		if !cloned {
			out = maps.Clone(payload)
			cloned = true
		}
		out[key] = encoded
	}
	return out
}

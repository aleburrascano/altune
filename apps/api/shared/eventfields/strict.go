package eventfields

import (
	"encoding/json"
	"slices"
	"sort"
)

const maxNamedKeyLength = 40

func CheckStrict(event string, payload map[string]json.RawMessage, skip ...string) error {
	declared, known := specs[event]
	if !known {
		return &violationError{Path: "type", Problem: "has no declared fields"}
	}
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		field, found := declaredField(declared, key)
		if !found {
			return &violationError{Path: nameable(key), Problem: "is not a field of this event"}
		}
		if slices.Contains(skip, key) {
			continue
		}
		if err := checkValue(field, key, payload[key]); err != nil {
			return err
		}
	}
	return nil
}

func nameable(key string) string {
	if key == "" || len(key) > maxNamedKeyLength {
		return "(field)"
	}
	for i := range len(key) {
		b := key[i]
		if (b < 'a' || b > 'z') && (b < '0' || b > '9') && b != '_' {
			return "(field)"
		}
	}
	return key
}

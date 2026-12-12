package domain

import "encoding/json"

type sessionCondition struct {
	field  string
	values map[string]bool
}

func (c sessionCondition) holds(payload Payload) bool {
	raw, present := payload[c.field]
	var value string
	return present && json.Unmarshal(raw, &value) == nil && c.values[value]
}

func signedOutOnly(eventType string, payload Payload) bool {
	if sessionlessEventTypes[eventType] {
		return true
	}
	condition, conditional := sessionConditions[eventType]
	return conditional && condition.holds(payload)
}

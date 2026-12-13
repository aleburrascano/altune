package events

import (
	"encoding/json"
	"fmt"
)

const correlationIDField = "correlation_id"

type correlated struct {
	CorrelationID string `json:"correlation_id,omitempty"`
}

type frame struct {
	evt Event
}

func NewFrame(evt Event) json.Marshaler {
	return frame{evt: evt}
}

func (f frame) MarshalJSON() ([]byte, error) {
	body, err := json.Marshal(f.evt.Payload)
	if err != nil {
		return nil, fmt.Errorf("marshal the %s payload: %w", f.evt.Type, err)
	}
	return body, nil
}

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
	evt := f.evt
	body, err := json.Marshal(evt.Payload)
	if err != nil {
		return nil, fmt.Errorf("marshal the %s payload: %w", evt.Type, err)
	}
	if evt.CorrelationID.IsZero() {
		return body, nil
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("read the %s payload fields: %w", evt.Type, err)
	}
	id, err := json.Marshal(evt.CorrelationID)
	if err != nil {
		return nil, fmt.Errorf("marshal the correlation id: %w", err)
	}
	fields[correlationIDField] = id
	out, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("marshal the %s frame data: %w", evt.Type, err)
	}
	return out, nil
}

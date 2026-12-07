package events

import (
	"fmt"
	"strconv"
)

func ParseEventID(raw string) (uint64, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("event id %q: %w", raw, err)
	}
	return id, nil
}

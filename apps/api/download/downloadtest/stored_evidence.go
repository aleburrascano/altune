package downloadtest

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"encoding/json"
	"fmt"
)

func StoredEvidence(acquired core.AcquisitionEvidence) json.RawMessage {
	raw, err := evidence.Write(acquired)
	if err != nil {
		panic(fmt.Sprintf("encode the stored evidence: %v", err))
	}
	return raw
}

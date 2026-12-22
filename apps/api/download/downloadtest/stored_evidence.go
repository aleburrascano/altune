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

func StoredUpgradeProgress(progress core.UpgradeProgress) json.RawMessage {
	stored := map[string]any{"in_place_generation": progress.InPlaceGeneration}
	if progress.Tries != 0 {
		stored["upgrade_tries"] = progress.Tries
	}
	if !progress.TriedAt.IsZero() {
		stored["upgrade_tried_at"] = progress.TriedAt
	}
	if progress.LastOutcome != "" {
		stored["upgrade_last_outcome"] = progress.LastOutcome
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		panic(fmt.Sprintf("encode the stored upgrade progress: %v", err))
	}
	return raw
}

package attempts

import (
	"altune/api/download/internal/core"
	"fmt"
)

const (
	OtherVersionLengthUnknown = "other version, length unknown"
	OtherVersionOffLengthFmt  = "other version %.0fs off the expected length"
)

func OtherVersionLengthReason(evidence core.AcquisitionEvidence) string {
	if evidence.DurationDeltaSeconds == nil {
		return OtherVersionLengthUnknown
	}
	return fmt.Sprintf(OtherVersionOffLengthFmt, *evidence.DurationDeltaSeconds)
}

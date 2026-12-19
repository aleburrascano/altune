package pipeline

import (
	"altune/api/download/internal/ports"
	"errors"
)

type VerificationPorts struct {
	Identifier      ports.AudioIdentifier
	RecordingLookup ports.RecordingLookup
	Rerecordings    ports.RerecordingFinder
	Previews        ports.PreviewMatcher
	Recordings      ports.RecordingResolver
}

func (v VerificationPorts) validate(owner string) error {
	return errors.Join(
		MissingPort(owner, "Identifier", v.Identifier),
		MissingPort(owner, "RecordingLookup", v.RecordingLookup),
		MissingPort(owner, "Rerecordings", v.Rerecordings),
		MissingPort(owner, "Previews", v.Previews),
		MissingPort(owner, "Recordings", v.Recordings),
	)
}

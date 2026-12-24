package downloadtest

import "altune/api/download/internal/core"

type (
	Grade               = core.Grade
	AcquisitionEvidence = core.AcquisitionEvidence
	InPlaceRecord       = core.InPlaceRecord
)

const (
	Ungraded      = core.Ungraded
	BestAvailable = core.BestAvailable
)

var (
	WorstFirst        = core.WorstFirst
	GradeAfterInPlace = core.GradeAfterInPlace
)

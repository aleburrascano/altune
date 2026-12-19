package downloadtest

import "altune/api/download/internal/core"

type Grade = core.Grade

const (
	Ungraded      = core.Ungraded
	BestAvailable = core.BestAvailable
)

var (
	WorstFirst        = core.WorstFirst
	GradeAfterInPlace = core.GradeAfterInPlace
)

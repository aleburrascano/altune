package downloadtest

import "altune/go-api/internal/download/internal/domain"

type Grade = domain.Grade

const (
	Ungraded      = domain.Ungraded
	BestAvailable = domain.BestAvailable
)

var (
	WorstFirst        = domain.WorstFirst
	GradeAfterInPlace = domain.GradeAfterInPlace
)

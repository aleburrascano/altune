package domain

import "slices"

const Ungraded = GradeD

var worstToBest = []Grade{GradeF, GradeD, GradeC, GradeB, GradeA, GradeAUser}

func GradeAfterInPlace(stored Grade, record InPlaceRecord) Grade {
	recorded := Grade(record.Grade)
	if recorded == "" || stored.IsBestAvailable() || (!record.MayLower && !recorded.Beats(stored)) {
		return stored
	}
	return recorded
}

func WorstFirst() []Grade { return slices.Clone(worstToBest) }

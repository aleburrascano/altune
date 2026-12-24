package core

import "slices"

const Ungraded = GradeD

var worstToBest = []Grade{GradeF, GradeD, GradeC, GradeB, GradeA, GradeAUser}

func GradeAfterInPlace(stored Grade, record InPlaceRecord) Grade {
	if written, ok := GradeWrittenInPlace(stored, record); ok {
		return written
	}
	return stored
}

func GradeWrittenInPlace(stored Grade, record InPlaceRecord) (Grade, bool) {
	recorded := Grade(record.Grade)
	if stored == "" {
		stored = Ungraded
	}
	if recorded == "" || stored.IsBestAvailable() || (!record.MayLower && !recorded.Beats(stored)) {
		return "", false
	}
	return recorded, true
}

func WorstFirst() []Grade { return slices.Clone(worstToBest) }

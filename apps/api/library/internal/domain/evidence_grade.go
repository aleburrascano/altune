package domain

import "slices"

const (
	UngradedGrade      = "D"
	BestAvailableGrade = "best_available"
)

var gradesWorstToBest = []string{"F", "D", "C", "B", "A", "A_user"}

func gradeRank(grade string) int {
	return slices.Index(gradesWorstToBest, grade)
}

func ResolveEvidenceGrade(stored, proposed string, mayLower bool) string {
	if stored == "" {
		stored = UngradedGrade
	}
	switch {
	case proposed == "", stored == BestAvailableGrade:
		return ""
	case mayLower:
		return proposed
	case gradeRank(proposed) >= 0 && gradeRank(stored) >= 0 && gradeRank(proposed) > gradeRank(stored):
		return proposed
	}
	return ""
}

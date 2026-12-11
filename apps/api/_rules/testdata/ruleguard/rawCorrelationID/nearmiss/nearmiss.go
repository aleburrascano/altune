package nearmiss

import "altune/api/shared/correlation"

func FromHeader(raw string) correlation.ID {
	return correlation.Lenient(raw)
}

func Text(id correlation.ID) string {
	return string(id)
}

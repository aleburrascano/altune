package probe

import "altune/api/shared/correlation"

func FromHeader(raw string) correlation.ID {
	return correlation.ID(raw)
}

package domain

import "time"

const (
	specBurnLong  = time.Hour
	specBurnShort = 5 * time.Minute
)

func SpecBurnPolicy() BurnPolicy {
	return BurnPolicy{
		Threshold: 14.4,
		Long:      specBurnLong,
		Short:     specBurnShort,
		MinTotal:  20,
		MinBad:    3,
	}
}

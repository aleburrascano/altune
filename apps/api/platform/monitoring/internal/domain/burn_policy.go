package domain

import "time"

func SpecBurnPolicy() BurnPolicy {
	return BurnPolicy{
		Threshold: 14.4,
		Long:      time.Hour,
		Short:     5 * time.Minute,
		MinTotal:  20,
		MinBad:    3,
	}
}

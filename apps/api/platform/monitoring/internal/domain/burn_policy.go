package domain

import (
	"errors"
	"fmt"
	"time"
)

var ErrUnknownBurnPolicy = errors.New("slo: the alert policy is not in the generated alerts")

func PolicyOf(alert SLOAlertSpec) BurnPolicy {
	return BurnPolicy{
		Threshold: alert.Threshold,
		Long:      time.Duration(alert.LongSeconds) * time.Second,
		Short:     time.Duration(alert.ShortSeconds) * time.Second,
		MinTotal:  uint64(max(alert.MinTotal, 0)),
		MinBad:    uint64(max(alert.MinBad, 0)),
	}
}

func BurnPolicies(alerts []SLOAlertSpec) map[string]BurnPolicy {
	policies := make(map[string]BurnPolicy, len(alerts))
	for _, alert := range alerts {
		policies[alert.Name] = PolicyOf(alert)
	}
	return policies
}

func PolicyFor(policies map[string]BurnPolicy, spec SLOSpec) (BurnPolicy, error) {
	policy, ok := policies[spec.Policy]
	if !ok {
		return BurnPolicy{}, fmt.Errorf("%w: %s names %q", ErrUnknownBurnPolicy, spec.Name, spec.Policy)
	}
	return policy, nil
}

package resilience

import (
	"errors"
	"fmt"
	"math"
	"time"
)

const defaultFactor = 2

var (
	errBaseNotPositive = errors.New("backoff: base must be positive")
	errCapNotPositive  = errors.New("backoff: cap must be positive")
	errCapBelowBase    = errors.New("backoff: cap must not be below the base")
	errFactorBelowTwo  = errors.New("backoff: factor must be at least 2")
	errSpreadOutside   = errors.New("backoff: spread must be within [0, 1]")
)

type BackoffPolicy struct {
	base   time.Duration
	limit  time.Duration
	factor int64
	spread float64
}

type BackoffSettings struct {
	Factor int
	Spread float64
}

func (s BackoffSettings) apply(p *BackoffPolicy) error {
	if s.Factor != 0 && s.Factor < defaultFactor {
		return fmt.Errorf("%w, got %d", errFactorBelowTwo, s.Factor)
	}
	if s.Factor != 0 {
		p.factor = int64(s.Factor)
	}
	if s.Spread < 0 || s.Spread > 1 || math.IsNaN(s.Spread) {
		return fmt.Errorf("%w, got %v", errSpreadOutside, s.Spread)
	}
	p.spread = s.Spread
	return nil
}

func capped(base, limit time.Duration, settings BackoffSettings) (BackoffPolicy, error) {
	if limit <= 0 {
		return BackoffPolicy{}, fmt.Errorf("%w, got %v", errCapNotPositive, limit)
	}
	if limit < base {
		return BackoffPolicy{}, fmt.Errorf("%w: base %v, cap %v", errCapBelowBase, base, limit)
	}
	return build(base, limit, settings)
}

func uncapped(base time.Duration, settings BackoffSettings) (BackoffPolicy, error) {
	return build(base, time.Duration(math.MaxInt64), settings)
}

func MustCappedBackoff(base, limit time.Duration, settings BackoffSettings) BackoffPolicy {
	p, err := capped(base, limit, settings)
	if err != nil {
		panic(err)
	}
	return p
}

func MustUncappedBackoff(base time.Duration, settings BackoffSettings) BackoffPolicy {
	p, err := uncapped(base, settings)
	if err != nil {
		panic(err)
	}
	return p
}

func build(base, limit time.Duration, settings BackoffSettings) (BackoffPolicy, error) {
	if base <= 0 {
		return BackoffPolicy{}, fmt.Errorf("%w, got %v", errBaseNotPositive, base)
	}
	p := BackoffPolicy{base: base, limit: limit, factor: defaultFactor}
	if err := settings.apply(&p); err != nil {
		return BackoffPolicy{}, err
	}
	return p, nil
}

func (p BackoffPolicy) Ceiling(attempt int) time.Duration {
	d := p.base
	for i := 1; i < attempt && d < p.limit; i++ {
		if int64(d) > int64(p.limit)/p.factor {
			return p.limit
		}
		d = time.Duration(int64(d) * p.factor)
	}
	return min(d, p.limit)
}

func (p BackoffPolicy) DelayAt(attempt int, unit float64) time.Duration {
	ceiling := p.Ceiling(attempt)
	if p.spread <= 0 {
		half := ceiling / 2
		return half + time.Duration(unit*float64(ceiling-half))
	}
	delta := time.Duration((unit*2 - 1) * p.spread * float64(ceiling))
	if delta > 0 && ceiling > time.Duration(math.MaxInt64)-delta {
		return time.Duration(math.MaxInt64)
	}
	return ceiling + delta
}

package learning

import (
	"cmp"
	"errors"
	"fmt"
)

var ErrLoosened = errors.New("floorgate: a flag asks for less than the model now live achieves, so a refit could do worse than what is live; pass -accept-regression to accept that on purpose")

const MRRTolerance = 1e-6

type FloorGate struct {
	AcceptRegression bool
	loosened         []string
}

func (g *FloorGate) Loosened() []string { return g.loosened }

func AtLeast[T cmp.Ordered](g *FloorGate, name string, live T, asked *T) (T, error) {
	if asked == nil || *asked >= live {
		return pick(live, asked), nil
	}
	return loosen(g, name, live, *asked)
}

func AtMost[T cmp.Ordered](g *FloorGate, name string, live T, asked *T) (T, error) {
	if asked == nil || *asked <= live {
		return pick(live, asked), nil
	}
	return loosen(g, name, live, *asked)
}

func pick[T any](live T, asked *T) T {
	if asked == nil {
		return live
	}
	return *asked
}

func loosen[T cmp.Ordered](g *FloorGate, name string, live, asked T) (T, error) {
	if !g.AcceptRegression {
		return live, fmt.Errorf("%w: %s is %v in the live model and the flag asks for %v", ErrLoosened, name, live, asked)
	}
	g.loosened = append(g.loosened, name)
	return asked, nil
}

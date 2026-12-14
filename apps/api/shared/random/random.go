package random

import "math/rand/v2"

type Unit func() float64

func Real() float64 {
	return rand.Float64()
}

func Seeded(seed uint64) Unit {
	source := rand.New(rand.NewPCG(seed, seed))
	return source.Float64
}

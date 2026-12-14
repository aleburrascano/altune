package votesfit

import (
	"errors"
	"math"
)

const (
	maxIterations = 60
	maxBacktracks = 30
	convergedStep = 1e-8
	pivotFloor    = 1e-12
)

var errSingular = errors.New("votesfit: the Newton system is singular")

type weighted struct {
	slate *slate
	coef  float64
}

func weigh(taps []tap, drop float64) []weighted {
	var items []weighted
	for _, t := range taps {
		mass := make([]float64, len(t.slates))
		total := 0.0
		for i, s := range t.slates {
			mass[i] = math.Pow(drop, float64(s.dropped)) * math.Pow(1-drop, float64(s.kept))
			total += mass[i]
		}
		if total == 0 {
			continue
		}
		for i := range t.slates {
			if mass[i] > 0 {
				items = append(items, weighted{slate: &t.slates[i], coef: mass[i] / total / float64(len(taps))})
			}
		}
	}
	return items
}

func fit(items []weighted, width int, lambda float64) ([]float64, error) {
	theta := make([]float64, width)
	loss := objective(items, theta, lambda)
	for range maxIterations {
		grad, hess := newtonSystem(items, theta, lambda)
		step, err := solve(hess, grad)
		if err != nil {
			return nil, err
		}
		next, nextLoss := backtrack(items, theta, step, lambda, loss)
		moved := 0.0
		for i := range theta {
			moved = math.Max(moved, math.Abs(theta[i]-next[i]))
		}
		theta, loss = next, nextLoss
		if moved < convergedStep {
			break
		}
	}
	return theta, nil
}

func backtrack(items []weighted, theta, step []float64, lambda, loss float64) ([]float64, float64) {
	scale := 1.0
	for range maxBacktracks {
		next := make([]float64, len(theta))
		for i := range next {
			next[i] = theta[i] - scale*step[i]
		}
		if nextLoss := objective(items, next, lambda); nextLoss <= loss {
			return next, nextLoss
		}
		scale /= 2
	}
	return theta, loss
}

func dot(theta, x []float64) float64 {
	s := 0.0
	for i, v := range x {
		s += theta[i] * v
	}
	return s
}

func listLoss(s *slate, theta []float64) float64 {
	scores := make([]float64, len(s.rows))
	top := math.Inf(-1)
	for i, x := range s.rows {
		scores[i] = dot(theta, x)
		top = math.Max(top, scores[i])
	}
	z := 0.0
	for _, v := range scores {
		z += math.Exp(v - top)
	}
	target := 0.0
	for _, i := range s.targets {
		target += scores[i]
	}
	return top + math.Log(z) - target/float64(len(s.targets))
}

func objective(items []weighted, theta []float64, lambda float64) float64 {
	total := 0.0
	for _, it := range items {
		total += it.coef * listLoss(it.slate, theta)
	}
	for _, w := range theta {
		total += lambda * w * w
	}
	return total
}

func newtonSystem(items []weighted, theta []float64, lambda float64) (grad []float64, hess [][]float64) {
	width := len(theta)
	grad = make([]float64, width)
	hess = make([][]float64, width)
	for i := range hess {
		hess[i] = make([]float64, width)
	}
	for _, it := range items {
		accumulate(it, theta, grad, hess)
	}
	for i := range width {
		for j := range i {
			hess[i][j] = hess[j][i]
		}
		grad[i] += 2 * lambda * theta[i]
		hess[i][i] += 2 * lambda
	}
	return grad, hess
}

func accumulate(it weighted, theta, grad []float64, hess [][]float64) {
	s := it.slate
	width := len(theta)
	probs := make([]float64, len(s.rows))
	top := math.Inf(-1)
	for i, x := range s.rows {
		probs[i] = dot(theta, x)
		top = math.Max(top, probs[i])
	}
	z := 0.0
	for i := range probs {
		probs[i] = math.Exp(probs[i] - top)
		z += probs[i]
	}
	mean := make([]float64, width)
	for i, x := range s.rows {
		p := probs[i] / z
		for a := range width {
			mean[a] += p * x[a]
			for b := a; b < width; b++ {
				hess[a][b] += it.coef * p * x[a] * x[b]
			}
		}
	}
	for a := range width {
		for b := a; b < width; b++ {
			hess[a][b] -= it.coef * mean[a] * mean[b]
		}
	}
	for _, i := range s.targets {
		for a := range width {
			grad[a] -= it.coef * s.rows[i][a] / float64(len(s.targets))
		}
	}
	for a := range width {
		grad[a] += it.coef * mean[a]
	}
}

func solve(a [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	rhs := append([]float64(nil), b...)
	for col := range n {
		pivot := pivotRow(a, col)
		if math.Abs(a[pivot][col]) < pivotFloor {
			return nil, errSingular
		}
		a[col], a[pivot] = a[pivot], a[col]
		rhs[col], rhs[pivot] = rhs[pivot], rhs[col]
		for row := col + 1; row < n; row++ {
			factor := a[row][col] / a[col][col]
			for k := col; k < n; k++ {
				a[row][k] -= factor * a[col][k]
			}
			rhs[row] -= factor * rhs[col]
		}
	}
	return backSubstitute(a, rhs), nil
}

func pivotRow(a [][]float64, col int) int {
	pivot := col
	for row := col + 1; row < len(a); row++ {
		if math.Abs(a[row][col]) > math.Abs(a[pivot][col]) {
			pivot = row
		}
	}
	return pivot
}

func backSubstitute(a [][]float64, b []float64) []float64 {
	x := make([]float64, len(b))
	for row := len(b) - 1; row >= 0; row-- {
		sum := b[row]
		for k := row + 1; k < len(b); k++ {
			sum -= a[row][k] * x[k]
		}
		x[row] = sum / a[row][row]
	}
	return x
}

package learning

import (
	"errors"
	"math"
	"slices"
)

const (
	voteMaxIterations = 60
	voteMaxBacktracks = 30
	voteConvergedStep = 1e-8
	votePivotFloor    = 1e-12
)

var errVoteSingular = errors.New("votesfit: the Newton system is singular")

type weighted struct {
	slate *slate
	coef  float64
}

func weigh(taps []tap, drop, refusal float64) []weighted {
	var items []weighted
	positives := 0
	for _, t := range taps {
		if !t.refusal {
			positives++
		}
	}
	for _, t := range taps {
		scale := 1.0
		if t.refusal {
			scale = refusal
		}
		items = append(items, weighTap(t, drop, scale/float64(max(positives, 1)))...)
	}
	return items
}

func weighTap(t tap, drop, scale float64) []weighted {
	if scale == 0 {
		return nil
	}
	mass := make([]float64, len(t.slates))
	total := 0.0
	for i, s := range t.slates {
		mass[i] = math.Pow(drop, float64(s.dropped)) * math.Pow(1-drop, float64(s.kept))
		total += mass[i]
	}
	var items []weighted
	for i := range t.slates {
		if mass[i] > 0 && total > 0 {
			items = append(items, weighted{slate: &t.slates[i], coef: scale * mass[i] / total})
		}
	}
	return items
}

func fitVotes(items []weighted, width int, lambda float64) ([]float64, error) {
	theta := make([]float64, width)
	loss := voteObjective(items, theta, lambda)
	for range voteMaxIterations {
		grad, hess := voteNewton(items, theta, lambda)
		step, err := voteSolve(hess, grad)
		if err != nil {
			return nil, err
		}
		next, nextLoss := voteBacktrack(items, theta, step, lambda, loss)
		moved := 0.0
		for i := range theta {
			moved = math.Max(moved, math.Abs(theta[i]-next[i]))
		}
		theta, loss = next, nextLoss
		if moved < voteConvergedStep {
			break
		}
	}
	return theta, nil
}

func voteBacktrack(items []weighted, theta, step []float64, lambda, loss float64) ([]float64, float64) {
	scale := 1.0
	for range voteMaxBacktracks {
		next := make([]float64, len(theta))
		for i := range next {
			next[i] = theta[i] - scale*step[i]
		}
		if nextLoss := voteObjective(items, next, lambda); nextLoss <= loss {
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

func scoresOf(s *slate, theta []float64) (scores []float64, top float64) {
	scores = make([]float64, len(s.rows))
	top = math.Inf(-1)
	for i, x := range s.rows {
		scores[i] = dot(theta, x)
		top = math.Max(top, scores[i])
	}
	return scores, top
}

func logSumExp(scores []float64, skip []int) float64 {
	top := math.Inf(-1)
	for i, v := range scores {
		if !slices.Contains(skip, i) {
			top = math.Max(top, v)
		}
	}
	z := 0.0
	for i, v := range scores {
		if !slices.Contains(skip, i) {
			z += math.Exp(v - top)
		}
	}
	return top + math.Log(z)
}

func listLoss(s *slate, theta []float64) float64 {
	scores, top := scoresOf(s, theta)
	if len(s.refused) > 0 {
		return logSumExp(scores, nil) - logSumExp(scores, s.refused)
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

func voteObjective(items []weighted, theta []float64, lambda float64) float64 {
	total := 0.0
	for _, it := range items {
		total += it.coef * listLoss(it.slate, theta)
	}
	for _, w := range theta {
		total += lambda * w * w
	}
	return total
}

func voteNewton(items []weighted, theta []float64, lambda float64) (grad []float64, hess [][]float64) {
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
	if len(s.refused) > 0 {
		accumulateRefusedGradient(it, probs, mean, grad)
		return
	}
	accumulateTargetGradient(it, mean, grad)
}

func accumulateTargetGradient(it weighted, mean, grad []float64) {
	s := it.slate
	for _, i := range s.targets {
		for a := range grad {
			grad[a] -= it.coef * s.rows[i][a] / float64(len(s.targets))
		}
	}
	for a := range grad {
		grad[a] += it.coef * mean[a]
	}
}

func accumulateRefusedGradient(it weighted, probs, mean, grad []float64) {
	s := it.slate
	kept := make([]float64, len(mean))
	total := 0.0
	for i, x := range s.rows {
		if slices.Contains(s.refused, i) {
			continue
		}
		total += probs[i]
		for a := range kept {
			kept[a] += probs[i] * x[a]
		}
	}
	for a := range grad {
		grad[a] += it.coef * (mean[a] - kept[a]/total)
	}
}

func voteSolve(a [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	rhs := append([]float64(nil), b...)
	for col := range n {
		pivot := pivotRow(a, col)
		if math.Abs(a[pivot][col]) < votePivotFloor {
			return nil, errVoteSingular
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

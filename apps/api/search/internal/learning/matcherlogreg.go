package learning

import (
	"altune/api/search/internal/domain"
	"errors"
	"math"
	"slices"
	"sort"
)

const (
	dim              = len(domain.PairFeatures{})
	params           = dim + 1
	maxIterations    = 100
	maxBacktracks    = 30
	convergedStep    = 1e-7
	ridgeFloor       = 1e-9
	probabilityFloor = 1e-12
)

var errSingular = errors.New("matchertrain: the normal equations are singular")

type sample struct {
	x     domain.PairFeatures
	y     float64
	group string
}

type fitted struct {
	weights [dim]float64
	bias    float64
	mean    [dim]float64
	scale   [dim]float64
}

func standardization(rows []sample) (mean, scale [dim]float64) {
	n := float64(len(rows))
	for _, r := range rows {
		for i, v := range r.x {
			mean[i] += v / n
		}
	}
	for _, r := range rows {
		for i, v := range r.x {
			scale[i] += (v - mean[i]) * (v - mean[i]) / n
		}
	}
	for i := range scale {
		scale[i] = math.Sqrt(scale[i])
		if scale[i] == 0 {
			scale[i] = 1
		}
	}
	return mean, scale
}

func (f fitted) probability(x domain.PairFeatures) float64 {
	logit := f.bias
	for i, v := range x {
		logit += f.weights[i] * (v - f.mean[i]) / f.scale[i]
	}
	return 1 / (1 + math.Exp(-logit))
}

func fit(rows []sample, lambda float64) (fitted, error) {
	f := fitted{}
	f.mean, f.scale = standardization(rows)
	penalty := lambda * float64(len(rows))
	theta := make([]float64, params)
	loss := objective(rows, f, theta, penalty)
	for range maxIterations {
		grad, hess := newtonSystem(rows, f, theta, penalty)
		step, err := solve(hess, grad)
		if err != nil {
			return fitted{}, err
		}
		next, nextLoss := backtrack(rows, f, theta, step, penalty, loss)
		moved := maxAbsDiff(theta, next)
		theta, loss = next, nextLoss
		if moved < convergedStep {
			break
		}
	}
	copy(f.weights[:], theta[:dim])
	f.bias = theta[dim]
	return f, nil
}

func backtrack(rows []sample, f fitted, theta, step []float64, penalty, loss float64) ([]float64, float64) {
	scale := 1.0
	for range maxBacktracks {
		next := make([]float64, params)
		for i := range next {
			next[i] = theta[i] - scale*step[i]
		}
		if nextLoss := objective(rows, f, next, penalty); nextLoss <= loss {
			return next, nextLoss
		}
		scale /= 2
	}
	return theta, loss
}

func maxAbsDiff(a, b []float64) float64 {
	worst := 0.0
	for i := range a {
		worst = math.Max(worst, math.Abs(a[i]-b[i]))
	}
	return worst
}

func logit(f fitted, theta []float64, x domain.PairFeatures) float64 {
	z := theta[dim]
	for i, v := range x {
		z += theta[i] * (v - f.mean[i]) / f.scale[i]
	}
	return z
}

func objective(rows []sample, f fitted, theta []float64, penalty float64) float64 {
	total := 0.0
	for _, r := range rows {
		z := logit(f, theta, r.x)
		total += math.Log1p(math.Exp(-math.Abs(z))) + math.Max(z, 0) - r.y*z
	}
	for _, w := range theta[:dim] {
		total += penalty / 2 * w * w
	}
	return total
}

func newtonSystem(rows []sample, f fitted, theta []float64, penalty float64) (grad []float64, hess [][]float64) {
	grad = make([]float64, params)
	hess = make([][]float64, params)
	for i := range hess {
		hess[i] = make([]float64, params)
	}
	var z [params]float64
	for _, r := range rows {
		for i, v := range r.x {
			z[i] = (v - f.mean[i]) / f.scale[i]
		}
		z[dim] = 1
		p := 1 / (1 + math.Exp(-logit(f, theta, r.x)))
		residual, curvature := p-r.y, p*(1-p)
		for i := range params {
			grad[i] += residual * z[i]
			for j := i; j < params; j++ {
				hess[i][j] += curvature * z[i] * z[j]
			}
		}
	}
	for i := range params {
		for j := range i {
			hess[i][j] = hess[j][i]
		}
		hess[i][i] += ridgeFloor
	}
	for i := range dim {
		grad[i] += penalty * theta[i]
		hess[i][i] += penalty
	}
	return grad, hess
}

func solve(a [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	for col := range n {
		pivot := pivotRow(a, col)
		if math.Abs(a[pivot][col]) < ridgeFloor/10 {
			return nil, errSingular
		}
		a[col], a[pivot] = a[pivot], a[col]
		b[col], b[pivot] = b[pivot], b[col]
		for row := col + 1; row < n; row++ {
			factor := a[row][col] / a[col][col]
			for k := col; k < n; k++ {
				a[row][k] -= factor * a[col][k]
			}
			b[row] -= factor * b[col]
		}
	}
	return backSubstitute(a, b), nil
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

func logLoss(ys, ps []float64) float64 {
	total := 0.0
	for i, y := range ys {
		p := math.Min(math.Max(ps[i], probabilityFloor), 1-probabilityFloor)
		total -= y*math.Log(p) + (1-y)*math.Log(1-p)
	}
	return total / float64(max(len(ys), 1))
}

func auc(ys, ps []float64) float64 {
	order := make([]int, len(ys))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return ps[order[a]] < ps[order[b]] })
	rankSum, positives := 0.0, 0.0
	for i := 0; i < len(order); {
		j := i
		for j < len(order) && ps[order[j]] == ps[order[i]] {
			j++
		}
		mid := float64(i+j+1) / 2
		for _, k := range order[i:j] {
			if ys[k] == 1 {
				rankSum += mid
				positives++
			}
		}
		i = j
	}
	negatives := float64(len(ys)) - positives
	if positives == 0 || negatives == 0 {
		return math.NaN()
	}
	return (rankSum - positives*(positives+1)/2) / (positives * negatives)
}

func quantile(sorted []float64, q float64) float64 {
	return sorted[min(int(q*float64(len(sorted))), len(sorted)-1)]
}

func sortedCopy(values []float64) []float64 {
	out := slices.Clone(values)
	slices.Sort(out)
	return out
}

func splitSamples(f folding, rows []sample, held int) (train, test []sample) {
	return splitFold(f, rows, func(r sample) string { return r.group }, held)
}

func groupsOf(rows []sample) []string {
	groups := make([]string, len(rows))
	for i, r := range rows {
		groups[i] = r.group
	}
	return groups
}

func chooseLambda(rows []sample, grid []float64, folds int) (float64, error) {
	cv := foldGroups(groupsOf(rows), folds)
	best, bestLoss := grid[0], 0.0
	for gi, lambda := range grid {
		loss := 0.0
		for held := range folds {
			train, test := splitSamples(cv, rows, held)
			m, err := fit(train, lambda)
			if err != nil {
				return 0, err
			}
			ys, ps := labelsAndScores(test, m)
			loss += logLoss(ys, ps) * float64(len(test))
		}
		if gi == 0 || loss < bestLoss {
			best, bestLoss = lambda, loss
		}
	}
	return best, nil
}

func labelsAndScores(rows []sample, m fitted) (ys, ps []float64) {
	ys = make([]float64, len(rows))
	ps = make([]float64, len(rows))
	for i, r := range rows {
		ys[i], ps[i] = r.y, m.probability(r.x)
	}
	return ys, ps
}

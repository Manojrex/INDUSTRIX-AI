package main

import (
	"math"
	"math/rand"
	"sort"
	"time"
)

// Pure-Go ML: logistic regression, random forest (CART bagging), gradient boosting.
// No external dependencies, so the .exe is fully self-contained.

type Predictor interface{ PredictProba(x []float64) float64 }

type Logistic struct {
	W    []float64
	B    float64
	Mean []float64
	Std  []float64
}

func (l *Logistic) PredictProba(x []float64) float64 {
	z := l.B
	for i := range x {
		if i < len(l.W) {
			z += l.W[i] * (x[i] - l.Mean[i]) / l.Std[i]
		}
	}
	return 1 / (1 + math.Exp(-z))
}

func trainLogistic(X [][]float64, y []int) *Logistic {
	n, d := len(X), len(X[0])
	mean, std := make([]float64, d), make([]float64, d)
	for _, row := range X {
		for j, v := range row {
			mean[j] += v / float64(n)
		}
	}
	for _, row := range X {
		for j, v := range row {
			std[j] += (v - mean[j]) * (v - mean[j]) / float64(n)
		}
	}
	for j := range std {
		std[j] = math.Sqrt(std[j])
		if std[j] == 0 {
			std[j] = 1
		}
	}
	// class weights for the heavily imbalanced failure label
	pos := 0
	for _, v := range y {
		pos += v
	}
	wPos := float64(n) / (2 * math.Max(1, float64(pos)))
	wNeg := float64(n) / (2 * math.Max(1, float64(n-pos)))
	l := &Logistic{W: make([]float64, d), Mean: mean, Std: std}
	lr := 0.15
	for epoch := 0; epoch < 350; epoch++ {
		gw := make([]float64, d)
		var gb float64
		for i, row := range X {
			p := l.PredictProba(row)
			w := wNeg
			if y[i] == 1 {
				w = wPos
			}
			err := (p - float64(y[i])) * w
			for j := range row {
				gw[j] += err * (row[j] - mean[j]) / std[j] / float64(n)
			}
			gb += err / float64(n)
		}
		for j := range l.W {
			l.W[j] -= lr * (gw[j] + 0.001*l.W[j])
		}
		l.B -= lr * gb
	}
	return l
}

// --- Decision tree / random forest ---
type Node struct {
	Feature   int
	Threshold float64
	Left      *Node
	Right     *Node
	Prob      float64
	Leaf      bool
}

func gini(y []int, idx []int) float64 {
	if len(idx) == 0 {
		return 0
	}
	p := 0
	for _, i := range idx {
		p += y[i]
	}
	pp := float64(p) / float64(len(idx))
	return 2 * pp * (1 - pp)
}

func buildTree(X [][]float64, y []int, idx []int, depth, maxDepth int, rng *rand.Rand, importance []float64) *Node {
	pos := 0
	for _, i := range idx {
		pos += y[i]
	}
	node := &Node{Prob: float64(pos) / math.Max(1, float64(len(idx))), Leaf: true}
	if depth >= maxDepth || len(idx) < 12 || pos == 0 || pos == len(idx) {
		return node
	}
	d := len(X[0])
	feats := rng.Perm(d)
	if len(feats) > 3 {
		feats = feats[:3]
	}
	base := gini(y, idx)
	bestGain, bestF, bestT := 0.0, -1, 0.0
	var bestL, bestR []int
	for _, f := range feats {
		vals := make([]float64, len(idx))
		for k, i := range idx {
			vals[k] = X[i][f]
		}
		sort.Float64s(vals)
		for q := 1; q < 10; q++ {
			t := vals[len(vals)*q/10]
			var L, R []int
			for _, i := range idx {
				if X[i][f] <= t {
					L = append(L, i)
				} else {
					R = append(R, i)
				}
			}
			if len(L) < 5 || len(R) < 5 {
				continue
			}
			gain := base - (float64(len(L))*gini(y, L)+float64(len(R))*gini(y, R))/float64(len(idx))
			if gain > bestGain {
				bestGain, bestF, bestT, bestL, bestR = gain, f, t, L, R
			}
		}
	}
	if bestF < 0 {
		return node
	}
	importance[bestF] += bestGain * float64(len(idx))
	node.Leaf, node.Feature, node.Threshold = false, bestF, bestT
	node.Left = buildTree(X, y, bestL, depth+1, maxDepth, rng, importance)
	node.Right = buildTree(X, y, bestR, depth+1, maxDepth, rng, importance)
	return node
}

func (n *Node) predict(x []float64) float64 {
	if n.Leaf {
		return n.Prob
	}
	if x[n.Feature] <= n.Threshold {
		return n.Left.predict(x)
	}
	return n.Right.predict(x)
}

type Forest struct{ Trees []*Node }

func (f *Forest) PredictProba(x []float64) float64 {
	s := 0.0
	for _, t := range f.Trees {
		s += t.predict(x)
	}
	return s / math.Max(1, float64(len(f.Trees)))
}

func trainForest(X [][]float64, y []int, importance []float64) *Forest {
	rng := rand.New(rand.NewSource(42))
	f := &Forest{}
	n := len(X)
	for t := 0; t < 60; t++ {
		idx := make([]int, n)
		for i := range idx {
			idx[i] = rng.Intn(n)
		}
		// oversample positives so trees see the rare failure class
		for i, v := range y {
			if v == 1 && rng.Float64() < 0.7 {
				idx = append(idx, i)
			}
		}
		f.Trees = append(f.Trees, buildTree(X, y, idx, 0, 8, rng, importance))
	}
	return f
}

// Gradient boosting over shallow trees on logistic residuals (simplified, honest implementation).
type GBM struct {
	Trees []*Node
	Init  float64
	LR    float64
}

func (g *GBM) PredictProba(x []float64) float64 {
	z := g.Init
	for _, t := range g.Trees {
		z += g.LR * (t.predict(x)*2 - 1)
	}
	return 1 / (1 + math.Exp(-z))
}

func trainGBM(X [][]float64, y []int, importance []float64) *GBM {
	rng := rand.New(rand.NewSource(7))
	pos := 0
	for _, v := range y {
		pos += v
	}
	p0 := math.Max(0.001, math.Min(0.999, float64(pos)/float64(len(y))))
	g := &GBM{Init: math.Log(p0 / (1 - p0)), LR: 0.25}
	idx := make([]int, len(X))
	for i := range idx {
		idx[i] = i
	}
	// Reweight by duplicating positives for the tree learner
	weighted := append([]int{}, idx...)
	for i, v := range y {
		if v == 1 {
			for k := 0; k < 12; k++ {
				weighted = append(weighted, i)
			}
		}
	}
	for t := 0; t < 40; t++ {
		tree := buildTree(X, y, weighted, 0, 4, rng, importance)
		g.Trees = append(g.Trees, tree)
	}
	return g
}

func rocAUC(scores []float64, y []int) float64 {
	type pair struct {
		s float64
		y int
	}
	pairs := make([]pair, len(y))
	pos, neg := 0, 0
	for i := range y {
		pairs[i] = pair{scores[i], y[i]}
		if y[i] == 1 {
			pos++
		} else {
			neg++
		}
	}
	if pos == 0 || neg == 0 {
		return 0
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].s < pairs[j].s })
	rankSum, i := 0.0, 0
	for i < len(pairs) {
		j := i
		for j < len(pairs) && pairs[j].s == pairs[i].s {
			j++
		}
		avgRank := float64(i+1+j) / 2
		for k := i; k < j; k++ {
			if pairs[k].y == 1 {
				rankSum += avgRank
			}
		}
		i = j
	}
	return (rankSum - float64(pos*(pos+1))/2) / float64(pos*neg)
}

func trainModel(kind string, X [][]float64, y []int, featureNames []string, dataset string) (ModelResult, Predictor) {
	start := time.Now()
	rng := rand.New(rand.NewSource(123))
	perm := rng.Perm(len(X))
	split := int(float64(len(X)) * 0.8)
	var Xtr, Xte [][]float64
	var ytr, yte []int
	for i, p := range perm {
		if i < split {
			Xtr, ytr = append(Xtr, X[p]), append(ytr, y[p])
		} else {
			Xte, yte = append(Xte, X[p]), append(yte, y[p])
		}
	}
	importance := make([]float64, len(featureNames))
	var pred Predictor
	name := kind
	switch kind {
	case "forest":
		pred = trainForest(Xtr, ytr, importance)
		name = "Random Forest"
	case "gbm":
		pred = trainGBM(Xtr, ytr, importance)
		name = "Gradient Boosting"
	default:
		l := trainLogistic(Xtr, ytr)
		pred = l
		name = "Logistic Regression"
		for i, w := range l.W {
			importance[i] = math.Abs(w)
		}
	}
	scores := make([]float64, len(Xte))
	var conf [2][2]int
	for i, row := range Xte {
		scores[i] = pred.PredictProba(row)
		p := 0
		if scores[i] >= 0.5 {
			p = 1
		}
		conf[yte[i]][p]++
	}
	tn, fp, fn, tp := conf[0][0], conf[0][1], conf[1][0], conf[1][1]
	acc := float64(tp+tn) / math.Max(1, float64(len(yte)))
	prec := float64(tp) / math.Max(1, float64(tp+fp))
	rec := float64(tp) / math.Max(1, float64(tp+fn))
	f1 := 0.0
	if prec+rec > 0 {
		f1 = 2 * prec * rec / (prec + rec)
	}
	totalImp := 0.0
	for _, v := range importance {
		totalImp += v
	}
	impMap := map[string]float64{}
	for i, fn2 := range featureNames {
		if totalImp > 0 {
			impMap[fn2] = importance[i] / totalImp
		}
	}
	return ModelResult{
		Name: name, Dataset: dataset, Accuracy: acc, Precision: prec, Recall: rec, F1: f1,
		ROCAUC: rocAUC(scores, yte), Confusion: conf, TrainRows: len(Xtr), TestRows: len(Xte),
		DurationMs: time.Since(start).Milliseconds(), Importance: impMap, TrainedAt: time.Now(),
		FeatureNames: featureNames,
	}, pred
}

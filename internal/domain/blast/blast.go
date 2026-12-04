// Package blast es el dominio: qué cambió en la dependencia, qué tests lo alcanzan, cuánto riesgo tiene cada uno
// y qué tan bien correlaciona el ranking con lo que se rompió de verdad. Es puro: no lee archivos ni corre nada.
package blast

import (
	"math"
	"sort"
)

// ChangeKind dice cómo cambió una función de la dependencia.
type ChangeKind string

// Tipos de cambio.
const (
	Modified ChangeKind = "modificada" // cambió lo que hace: llamadas, literales, operadores o control de flujo
	Refactor ChangeKind = "refactor"   // cambió el texto pero no la firma de comportamiento
	Removed  ChangeKind = "borrada"
)

// Fingerprint es la huella de una función: Hash del código normalizado y Behavior, un resumen de lo que hace
// (multiconjunto de llamadas, literales, operadores y palabras de control). Dos versiones con el mismo Behavior
// y distinto Hash son un refactor: renombres, variables intermedias, reordenamientos.
type Fingerprint struct {
	Hash     string `json:"hash"`
	Behavior string `json:"behavior"`
}

// weight es cuánto aporta al riesgo cada tipo de cambio.
func (p Policy) weight(k ChangeKind) float64 {
	if k == Refactor {
		return p.RefactorWeight
	}
	return 1
}

// Change es una función de la dependencia que cambió entre versiones.
type Change struct {
	Symbol string     `json:"symbol"`
	Kind   ChangeKind `json:"kind"`
}

// DiffAPI compara huellas por símbolo de dos versiones. Las funciones nuevas no se informan: nadie las llama.
func DiffAPI(old, cur map[string]Fingerprint) []Change {
	var out []Change
	for sym, h := range old {
		switch nh, ok := cur[sym]; {
		case !ok:
			out = append(out, Change{Symbol: sym, Kind: Removed})
		case nh.Hash == h.Hash:
		case nh.Behavior == h.Behavior:
			out = append(out, Change{Symbol: sym, Kind: Refactor})
		default:
			out = append(out, Change{Symbol: sym, Kind: Modified})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// Graph es un grafo de llamadas dirigido por nombre de función.
type Graph map[string][]string

// Hit es una función cambiada alcanzada desde un test.
type Hit struct {
	Symbol string     `json:"symbol"`
	Kind   ChangeKind `json:"kind"`
	Dist   int        `json:"dist"`
	Path   []string   `json:"path"` // del test a la función, inclusive
}

// Reach hace BFS desde root y devuelve las funciones de targets alcanzadas, con la distancia mínima y un camino
// (el primero en orden lexicográfico de vecinos, para que la salida sea estable).
func Reach(g Graph, root string, targets map[string]ChangeKind) []Hit {
	prev := map[string]string{root: ""}
	dist := map[string]int{root: 0}
	queue := []string{root}
	var hits []Hit
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if kind, ok := targets[n]; ok && n != root {
			var path []string
			for x := n; x != ""; x = prev[x] {
				path = append([]string{x}, path...)
			}
			hits = append(hits, Hit{Symbol: n, Kind: kind, Dist: dist[n], Path: path})
		}
		next := append([]string(nil), g[n]...)
		sort.Strings(next)
		for _, m := range next {
			if _, seen := dist[m]; !seen {
				dist[m] = dist[n] + 1
				prev[m] = n
				queue = append(queue, m)
			}
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Dist != hits[j].Dist {
			return hits[i].Dist < hits[j].Dist
		}
		return hits[i].Symbol < hits[j].Symbol
	})
	return hits
}

// Test es un test del módulo.
type Test struct {
	ID   string `json:"id"`             // paquete.TestX, como lo informa go test
	Pkg  string `json:"pkg"`            // paquete bajo prueba (sin el sufijo _test)
	Node string `json:"node,omitempty"` // nombre en el grafo, si difiere de ID (tests externos, paquete_test)
}

func (t Test) root() string {
	if t.Node != "" {
		return t.Node
	}
	return t.ID
}

// Policy son los parámetros del puntaje.
type Policy struct {
	ChurnWeight    float64 // β: cuánto pesa el churn normalizado del paquete
	RefactorWeight float64 // peso de una función que cambió de texto pero no de comportamiento (1 = como cualquier cambio)
}

// DefaultPolicy es β = 0,5 y refactor = 0,25.
var DefaultPolicy = Policy{ChurnWeight: 0.5, RefactorWeight: 0.25}

// TestRisk es el riesgo de un test.
type TestRisk struct {
	Test  Test    `json:"test"`
	Score float64 `json:"score"`
	Hits  []Hit   `json:"hits,omitempty"`
}

// PackageRisk es el riesgo agregado de un paquete.
type PackageRisk struct {
	Pkg    string  `json:"pkg"`
	Score  float64 `json:"score"`
	Tests  int     `json:"tests"`
	AtRisk int     `json:"at_risk"`
	Churn  float64 `json:"churn"` // normalizado a [0, 1]
}

// NormalizeChurn divide por el máximo (0 si no hay historial).
func NormalizeChurn(raw map[string]float64) map[string]float64 {
	maxv := 0.0
	for _, v := range raw {
		maxv = math.Max(maxv, v)
	}
	out := map[string]float64{}
	for k, v := range raw {
		if maxv > 0 {
			out[k] = v / maxv
		}
	}
	return out
}

// Score calcula el riesgo de cada test: Σ peso(cambio)/d por función cambiada alcanzada, por 1 + β·churn.
func Score(tests []Test, g Graph, changed []Change, churn map[string]float64, p Policy) []TestRisk {
	targets := map[string]ChangeKind{}
	for _, c := range changed {
		targets[c.Symbol] = c.Kind
	}
	out := make([]TestRisk, 0, len(tests))
	for _, t := range tests {
		r := TestRisk{Test: t, Hits: Reach(g, t.root(), targets)}
		for _, h := range r.Hits {
			r.Score += p.weight(h.Kind) / float64(h.Dist)
		}
		r.Score *= 1 + p.ChurnWeight*churn[t.Pkg]
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Test.ID < out[j].Test.ID
	})
	return out
}

// Packages agrega el riesgo por paquete, ordenado de mayor a menor.
func Packages(risks []TestRisk, churn map[string]float64) []PackageRisk {
	by := map[string]*PackageRisk{}
	for _, r := range risks {
		pr := by[r.Test.Pkg]
		if pr == nil {
			pr = &PackageRisk{Pkg: r.Test.Pkg, Churn: churn[r.Test.Pkg]}
			by[r.Test.Pkg] = pr
		}
		pr.Tests++
		pr.Score += r.Score
		if r.Score > 0 {
			pr.AtRisk++
		}
	}
	out := make([]PackageRisk, 0, len(by))
	for _, pr := range by {
		out = append(out, *pr)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Pkg < out[j].Pkg
	})
	return out
}

func ranks(x []float64) []float64 {
	idx := make([]int, len(x))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return x[idx[a]] < x[idx[b]] })
	r := make([]float64, len(x))
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && x[idx[j+1]] == x[idx[i]] {
			j++
		}
		avg := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			r[idx[k]] = avg
		}
		i = j + 1
	}
	return r
}

// Spearman es la correlación de rangos (Pearson sobre rangos promedio, válido con empates). Devuelve NaN si
// alguna de las dos series es constante.
func Spearman(x, y []float64) float64 {
	if len(x) != len(y) || len(x) < 2 {
		return math.NaN()
	}
	rx, ry := ranks(x), ranks(y)
	mx, my := mean(rx), mean(ry)
	var sxy, sxx, syy float64
	for i := range rx {
		dx, dy := rx[i]-mx, ry[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return math.NaN()
	}
	return sxy / math.Sqrt(sxx*syy)
}

func mean(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

// Evaluation compara el ranking con los tests que se rompieron de verdad.
type Evaluation struct {
	PackageSpearman float64        `json:"package_spearman"`
	TestSpearman    float64        `json:"test_spearman"`
	Broken          int            `json:"broken"`
	Tests           int            `json:"tests"`
	BrokenAtRisk    int            `json:"broken_at_risk"` // rotos con riesgo > 0 (recall)
	AtRisk          int            `json:"at_risk"`        // tests con riesgo > 0
	BrokenByPkg     map[string]int `json:"broken_by_pkg"`
}

// Evaluate calcula Spearman por paquete (riesgo vs. cantidad de tests rotos) y por test (riesgo vs. 0/1).
func Evaluate(risks []TestRisk, broken map[string]bool) Evaluation {
	ev := Evaluation{Tests: len(risks), BrokenByPkg: map[string]int{}}
	var ts, tb []float64
	for _, r := range risks {
		b := 0.0
		if broken[r.Test.ID] {
			b = 1
			ev.Broken++
			ev.BrokenByPkg[r.Test.Pkg]++
			if r.Score > 0 {
				ev.BrokenAtRisk++
			}
		}
		if r.Score > 0 {
			ev.AtRisk++
		}
		ts, tb = append(ts, r.Score), append(tb, b)
	}
	var ps, pb []float64
	for _, pr := range Packages(risks, nil) {
		ps, pb = append(ps, pr.Score), append(pb, float64(ev.BrokenByPkg[pr.Pkg]))
	}
	ev.PackageSpearman = Spearman(ps, pb)
	ev.TestSpearman = Spearman(ts, tb)
	return ev
}

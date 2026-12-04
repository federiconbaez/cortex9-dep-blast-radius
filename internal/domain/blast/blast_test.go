package blast

import (
	"math"
	"reflect"
	"testing"
)

func TestDiffAPIKinds(t *testing.T) {
	old := map[string]Fingerprint{"m.A": {"1", "x"}, "m.B": {"2", "y"}, "m.C": {"3", "z"}, "m.D": {"4", "w"}}
	cur := map[string]Fingerprint{"m.A": {"1", "x"}, "m.B": {"9", "y"}, "m.C": {"8", "q"}, "m.New": {"5", "n"}}
	want := []Change{{"m.B", Refactor}, {"m.C", Modified}, {"m.D", Removed}}
	if got := DiffAPI(old, cur); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestReachShortestPathAndStableOrder(t *testing.T) {
	g := Graph{
		"T":   {"b", "a"},
		"a":   {"d.F"},
		"b":   {"c"},
		"c":   {"d.G", "d.F"},
		"x":   {"d.H"},
		"d.F": {"d.G"},
	}
	hits := Reach(g, "T", map[string]ChangeKind{"d.F": Modified, "d.G": Modified, "d.H": Modified})
	if len(hits) != 2 {
		t.Fatalf("d.H no es alcanzable: %v", hits)
	}
	if hits[0].Symbol != "d.F" || hits[0].Dist != 2 || !reflect.DeepEqual(hits[0].Path, []string{"T", "a", "d.F"}) {
		t.Fatalf("%+v", hits[0])
	}
	if hits[1].Symbol != "d.G" || hits[1].Dist != 3 {
		t.Fatalf("%+v", hits[1])
	}
}

func TestReachHandlesCycles(t *testing.T) {
	g := Graph{"T": {"a"}, "a": {"b"}, "b": {"a", "T", "d.F"}}
	if hits := Reach(g, "T", map[string]ChangeKind{"d.F": Modified}); len(hits) != 1 || hits[0].Dist != 3 {
		t.Fatal(hits)
	}
}

func TestScoreWeightsDistanceKindAndChurn(t *testing.T) {
	g := Graph{"p.T1": {"d.F"}, "p.T2": {"x"}, "x": {"d.F"}, "q.T3": {"d.R"}, "q.T4": {}}
	tests := []Test{{ID: "p.T1", Pkg: "p"}, {ID: "p.T2", Pkg: "p"}, {ID: "q.T3", Pkg: "q"}, {ID: "q.T4", Pkg: "q"}}
	changed := []Change{{"d.F", Modified}, {"d.R", Refactor}}
	churn := map[string]float64{"p": 1}
	r := Score(tests, g, changed, churn, DefaultPolicy)
	score := map[string]float64{}
	for _, x := range r {
		score[x.Test.ID] = x.Score
	}
	if score["p.T1"] != 1.5 || score["p.T2"] != 0.75 || score["q.T3"] != 0.25 || score["q.T4"] != 0 {
		t.Fatalf("%v", score)
	}
	if r[0].Test.ID != "p.T1" || r[3].Test.ID != "q.T4" {
		t.Fatal("orden")
	}
	pk := Packages(r, churn)
	if pk[0].Pkg != "p" || pk[0].Score != 2.25 || pk[0].AtRisk != 2 || pk[1].AtRisk != 1 || pk[1].Tests != 2 {
		t.Fatalf("%+v", pk)
	}
}

func TestScoreUsesNodeForExternalTests(t *testing.T) {
	g := Graph{"p_test.TestX": {"d.F"}}
	r := Score([]Test{{ID: "p.TestX", Pkg: "p", Node: "p_test.TestX"}}, g, []Change{{"d.F", Modified}}, nil, DefaultPolicy)
	if r[0].Score != 1 {
		t.Fatal(r)
	}
}

func TestSpearman(t *testing.T) {
	cases := []struct {
		x, y []float64
		want float64
	}{
		{[]float64{1, 2, 3, 4}, []float64{10, 20, 30, 40}, 1},
		{[]float64{1, 2, 3, 4}, []float64{4, 3, 2, 1}, -1},
		{[]float64{1, 2, 3, 4, 5}, []float64{2, 1, 4, 3, 5}, 0.8},
		// con empates: rangos x = 1, 2.5, 2.5, 4 → 4.5 / √(4.5·5)
		{[]float64{1, 2, 2, 3}, []float64{1, 2, 3, 4}, 0.9486832980505138},
	}
	for _, c := range cases {
		if got := Spearman(c.x, c.y); math.Abs(got-c.want) > 1e-12 {
			t.Fatalf("%v %v: %v, quería %v", c.x, c.y, got, c.want)
		}
	}
	if !math.IsNaN(Spearman([]float64{1, 1}, []float64{1, 2})) || !math.IsNaN(Spearman([]float64{1}, []float64{1})) {
		t.Fatal("serie constante o corta da NaN")
	}
}

func TestEvaluate(t *testing.T) {
	r := []TestRisk{
		{Test: Test{ID: "a.T1", Pkg: "a"}, Score: 2},
		{Test: Test{ID: "a.T2", Pkg: "a"}, Score: 1},
		{Test: Test{ID: "b.T1", Pkg: "b"}, Score: 0.5},
		{Test: Test{ID: "c.T1", Pkg: "c"}, Score: 0},
	}
	ev := Evaluate(r, map[string]bool{"a.T1": true, "a.T2": true, "b.T1": true})
	if ev.Broken != 3 || ev.BrokenAtRisk != 3 || ev.AtRisk != 3 || ev.BrokenByPkg["a"] != 2 || ev.PackageSpearman != 1 {
		t.Fatalf("%+v", ev)
	}
}

func TestParseNumstatAndChurnByPackage(t *testing.T) {
	out := "10\t2\tinvoice/invoice.go\n3\t0\tinvoice/invoice_test.go\n-\t-\tlogo.png\n\n5\t5\tmain.go\n1\t1\t{old => cart}/cart.go\n4\t0\tREADME.md\n"
	files := ParseNumstat(out)
	if files["invoice/invoice.go"] != 12 || files["cart/cart.go"] != 2 || files["logo.png"] != 0 {
		t.Fatalf("%v", files)
	}
	pk := ChurnByPackage("ex.com/m", files)
	if pk["ex.com/m/invoice"] != 15 || pk["ex.com/m"] != 10 || pk["ex.com/m/cart"] != 2 || len(pk) != 3 {
		t.Fatalf("%v", pk)
	}
	n := NormalizeChurn(pk)
	if n["ex.com/m/invoice"] != 1 || n["ex.com/m/cart"] != 2.0/15 {
		t.Fatalf("%v", n)
	}
	if NormalizeChurn(map[string]float64{"x": 0})["x"] != 0 {
		t.Fatal("sin historial: 0")
	}
}

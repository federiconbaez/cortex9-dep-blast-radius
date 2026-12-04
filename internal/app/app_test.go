package app

import (
	"errors"
	"testing"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

type fakeGraph struct{}

func (fakeGraph) Build(string, []string, string) (*ports.Program, error) {
	return &ports.Program{Module: "m", Graph: blast.Graph{"m/a.T1": {"d.F"}, "m/b.T2": {"d.G"}},
		Tests: []blast.Test{{ID: "m/a.T1", Pkg: "m/a"}, {ID: "m/b.T2", Pkg: "m/b"}, {ID: "m/c.T3", Pkg: "m/c"}}}, nil
}

type fakeAPI map[string]map[string]blast.Fingerprint

func (f fakeAPI) Fingerprints(dir, _ string) (map[string]blast.Fingerprint, error) {
	if v, ok := f[dir]; ok {
		return v, nil
	}
	return nil, errors.New("no existe")
}

type fakeMod struct{ broken map[string]bool }

func (fakeMod) Dir(string, string) (string, error) { return "old", nil }
func (f fakeMod) RunTests(string, string, string, []string, []blast.Test) (map[string]bool, error) {
	return f.broken, nil
}

type fakeChurn map[string]float64

func (f fakeChurn) Files(string) (map[string]float64, error) { return f, nil }

func deps() Deps {
	api := fakeAPI{
		"old": {"d.F": {Hash: "1", Behavior: "a"}, "d.G": {Hash: "2", Behavior: "b"}},
		"new": {"d.F": {Hash: "9", Behavior: "z"}, "d.G": {Hash: "2", Behavior: "b"}},
	}
	return Deps{Graph: fakeGraph{}, API: api, Mod: fakeMod{broken: map[string]bool{"m/a.T1": true}}, Churn: fakeChurn{"a/x.go": 10}}
}

func TestRankUsesCurrentVersionByDefault(t *testing.T) {
	r, err := Rank(deps(), Options{Dep: "d", NewDir: "new", Policy: blast.DefaultPolicy})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Changed) != 1 || r.Changed[0].Symbol != "d.F" || r.Algo != "vta" {
		t.Fatalf("%+v", r)
	}
	if r.Tests[0].Test.ID != "m/a.T1" || r.Tests[0].Score != 1.5 || r.Tests[1].Score != 0 {
		t.Fatalf("%+v", r.Tests)
	}
	if r.Packages[0].Pkg != "m/a" || r.Packages[0].Churn != 1 {
		t.Fatalf("%+v", r.Packages)
	}
}

func TestVerify(t *testing.T) {
	v, err := Verify(deps(), Options{Dep: "d", NewDir: "new", Policy: blast.DefaultPolicy})
	if err != nil || len(v.Broken) != 1 || v.Evaluation.BrokenAtRisk != 1 {
		t.Fatal(v, err)
	}
}

func TestRankErrors(t *testing.T) {
	if _, err := Rank(deps(), Options{Dep: "d"}); err == nil {
		t.Fatal("falta -new")
	}
	if _, err := Rank(deps(), Options{Dep: "d", NewDir: "otra"}); err == nil {
		t.Fatal("versión nueva inexistente")
	}
	d := deps()
	d.API = fakeAPI{"old": {}, "new": {}}
	if _, err := Rank(d, Options{Dep: "d", NewDir: "new"}); err == nil {
		t.Fatal("dependencia sin funciones")
	}
}

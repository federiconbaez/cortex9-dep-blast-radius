// Package app compone los puertos: qué cambió, quién lo alcanza, cuánto riesgo y, si se pide, qué se rompió.
package app

import (
	"fmt"
	"sort"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

// Deps son los adaptadores.
type Deps struct {
	Graph ports.CallGraph
	API   ports.APISource
	Mod   ports.ModGraph
	Churn ports.Churn
}

// Options describe un análisis.
type Options struct {
	Dir      string
	Dep      string
	OldDir   string // vacío: la versión que usa hoy el módulo
	NewDir   string
	Patterns []string
	Algo     string
	Policy   blast.Policy
}

// Result es el ranking.
type Result struct {
	Module   string              `json:"module"`
	Dep      string              `json:"dep"`
	Algo     string              `json:"algo"`
	Changed  []blast.Change      `json:"changed"`
	Tests    []blast.TestRisk    `json:"tests"`
	Packages []blast.PackageRisk `json:"packages"`
}

// Rank calcula el ranking de riesgo de una actualización.
func Rank(d Deps, o Options) (*Result, error) {
	if o.Dep == "" || o.NewDir == "" {
		return nil, fmt.Errorf("faltan -dep y -new")
	}
	old := o.OldDir
	if old == "" {
		var err error
		if old, err = d.Mod.Dir(o.Dir, o.Dep); err != nil {
			return nil, err
		}
	}
	before, err := d.API.Fingerprints(old, o.Dep)
	if err != nil {
		return nil, fmt.Errorf("versión actual de %s: %w", o.Dep, err)
	}
	if len(before) == 0 {
		return nil, fmt.Errorf("no encontré funciones de %s en %s", o.Dep, old)
	}
	after, err := d.API.Fingerprints(o.NewDir, o.Dep)
	if err != nil {
		return nil, fmt.Errorf("versión nueva de %s: %w", o.Dep, err)
	}
	prog, err := d.Graph.Build(o.Dir, o.Patterns, o.Algo)
	if err != nil {
		return nil, err
	}
	files, err := d.Churn.Files(o.Dir)
	if err != nil {
		return nil, err
	}
	churn := blast.NormalizeChurn(blast.ChurnByPackage(prog.Module, files))
	changed := blast.DiffAPI(before, after)
	risks := blast.Score(prog.Tests, prog.Graph, changed, churn, o.Policy)
	algo := o.Algo
	if algo == "" {
		algo = "vta"
	}
	return &Result{Module: prog.Module, Dep: o.Dep, Algo: algo, Changed: changed, Tests: risks,
		Packages: blast.Packages(risks, churn)}, nil
}

// Verification es el ranking más lo que se rompió de verdad.
type Verification struct {
	*Result
	Broken     []string         `json:"broken"`
	Evaluation blast.Evaluation `json:"evaluation"`
}

// Verify corre el ranking y después los tests reales con la versión nueva.
func Verify(d Deps, o Options) (*Verification, error) {
	r, err := Rank(d, o)
	if err != nil {
		return nil, err
	}
	known := make([]blast.Test, len(r.Tests))
	for i, t := range r.Tests {
		known[i] = t.Test
	}
	broken, err := d.Mod.RunTests(o.Dir, o.Dep, o.NewDir, o.Patterns, known)
	if err != nil {
		return nil, err
	}
	v := &Verification{Result: r, Evaluation: blast.Evaluate(r.Tests, broken)}
	for id := range broken {
		v.Broken = append(v.Broken, id)
	}
	sort.Strings(v.Broken)
	return v, nil
}

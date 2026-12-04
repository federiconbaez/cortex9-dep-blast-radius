// Package acceptance verifica el criterio: sobre el monorepo de ejemplo, el ranking por paquete correlaciona con
// los tests que se rompen de verdad al pasar money v1 → v2 con Spearman ≥ 0,7.
package acceptance

import (
	"testing"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/apisrc"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/churn"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/gomod"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/ssagraph"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/app"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
)

func verify(t *testing.T, algo string, p blast.Policy) blast.Evaluation {
	t.Helper()
	d := app.Deps{Graph: ssagraph.Builder{}, API: apisrc.Source{}, Mod: gomod.Go{}, Churn: churn.None{}}
	v, err := app.Verify(d, app.Options{Dir: "../../examples/shop", Dep: "example.com/money", NewDir: "../../examples/money-v2", Algo: algo, Policy: p})
	if err != nil {
		t.Fatal(err)
	}
	e := v.Evaluation
	t.Logf("%-4s refactor=%.2f  rotos %d/%d  rotos con riesgo %d/%d  tests con riesgo %2d  Spearman paquete %.3f  test %.3f",
		algo, p.RefactorWeight, e.Broken, e.Tests, e.BrokenAtRisk, e.Broken, e.AtRisk, e.PackageSpearman, e.TestSpearman)
	return e
}

func TestRankingCorrelatesWithRealBreakage(t *testing.T) {
	if testing.Short() {
		t.Skip("corre go test sobre el monorepo de ejemplo")
	}
	e := verify(t, "vta", blast.DefaultPolicy)
	if e.Broken == 0 || e.BrokenAtRisk != e.Broken {
		t.Fatalf("todo test roto tiene que tener riesgo > 0: %+v", e)
	}
	if e.PackageSpearman < 0.7 {
		t.Fatalf("Spearman por paquete %.3f < 0,7", e.PackageSpearman)
	}
	// Comparaciones informativas (no son criterio): CHA y sin distinguir refactors.
	verify(t, "cha", blast.DefaultPolicy)
	verify(t, "vta", blast.Policy{ChurnWeight: 0.5, RefactorWeight: 1})
}

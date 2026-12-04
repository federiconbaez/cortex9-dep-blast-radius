// Command blast estima qué paquetes y tests de tu módulo se rompen al actualizar una dependencia, antes de
// actualizarla: diff de la API por función, alcanzabilidad por VTA desde cada test y churn de git.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/apisrc"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/churn"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/gomod"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/adapters/ssagraph"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/app"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

const usage = `uso:
  blast rank   -dep MÓDULO -new DIR|VERSIÓN [-old DIR] [-dir .] [-algo vta|cha] [-churn git|none|ARCHIVO]
               [-since 180.days] [-churn-weight 0.5] [-refactor-weight 0.25] [-top 15] [-json] [-fail-above X] [PATRONES]
  blast verify (mismas opciones) [-min-spearman 0.7]

rank ordena tests y paquetes por riesgo; verify además corre los tests con la versión nueva (go.mod temporal,
el tuyo no se toca) y mide la correlación de Spearman entre el riesgo y lo que se rompió.
códigos: rank 0, o 1 si algún test supera -fail-above; verify 0 si Spearman por paquete ≥ -min-spearman, 1 si no;
2 error de uso o de análisis
`

var errUsage = errors.New("uso")

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	case "rank", "verify":
	default:
		_, _ = fmt.Fprintf(stderr, "blast: subcomando desconocido %q\n%s", args[0], usage)
		return 2
	}
	code, err := cmd(args[0], args[1:], stdout, stderr)
	if err != nil {
		if !errors.Is(err, errUsage) {
			_, _ = fmt.Fprintln(stderr, "blast:", err)
		} else {
			_, _ = fmt.Fprint(stderr, usage)
		}
		return 2
	}
	return code
}

func cmd(name string, args []string, stdout, stderr io.Writer) (int, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var o app.Options
	fs.StringVar(&o.Dir, "dir", ".", "módulo a analizar")
	fs.StringVar(&o.Dep, "dep", "", "module path de la dependencia")
	newSpec := fs.String("new", "", "versión nueva: directorio con su código o versión (v1.2.3)")
	fs.StringVar(&o.OldDir, "old", "", "versión actual (por defecto, la que resuelve go list -m)")
	fs.StringVar(&o.Algo, "algo", "vta", "grafo de llamadas: vta o cha")
	churnSpec := fs.String("churn", "git", "historial: git, none o un archivo con la salida de git log --numstat --format=")
	since := fs.String("since", "180.days", "ventana de git log")
	beta := fs.Float64("churn-weight", blast.DefaultPolicy.ChurnWeight, "peso β del churn")
	refactorW := fs.Float64("refactor-weight", blast.DefaultPolicy.RefactorWeight, "peso de un cambio que no altera el comportamiento")
	top := fs.Int("top", 15, "tests a mostrar")
	asJSON := fs.Bool("json", false, "salida JSON")
	failAbove := fs.Float64("fail-above", math.Inf(1), "exit 1 si algún test supera este riesgo")
	minRho := fs.Float64("min-spearman", 0.7, "verify: umbral de Spearman por paquete")
	if err := fs.Parse(args); err != nil {
		return 0, errUsage
	}
	if o.Dep == "" || *newSpec == "" {
		return 0, errUsage
	}
	o.Patterns = fs.Args()
	o.Policy = blast.Policy{ChurnWeight: *beta, RefactorWeight: *refactorW}
	var err error
	if o.NewDir, err = gomod.Resolve(o.Dir, o.Dep, *newSpec); err != nil {
		return 0, err
	}
	var ch ports.Churn
	switch *churnSpec {
	case "git":
		ch = churn.Git{Since: *since}
	case "none":
		ch = churn.None{}
	default:
		ch = churn.File{Path: *churnSpec}
	}
	d := app.Deps{Graph: ssagraph.Builder{}, API: apisrc.Source{}, Mod: gomod.Go{}, Churn: ch}

	if name == "rank" {
		r, err := app.Rank(d, o)
		if err != nil {
			return 0, err
		}
		if *asJSON {
			writeJSON(stdout, r)
		} else {
			printRank(stdout, r, *top)
		}
		for _, t := range r.Tests {
			if t.Score > *failAbove {
				return 1, nil
			}
		}
		return 0, nil
	}
	v, err := app.Verify(d, o)
	if err != nil {
		return 0, err
	}
	if *asJSON {
		writeJSON(stdout, v)
	} else {
		printRank(stdout, v.Result, *top)
		printVerify(stdout, v)
	}
	if math.IsNaN(v.Evaluation.PackageSpearman) || v.Evaluation.PackageSpearman < *minRho {
		return 1, nil
	}
	return 0, nil
}

func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func short(module, s string) string {
	return strings.ReplaceAll(s, module+"/", "")
}

func printRank(w io.Writer, r *app.Result, top int) {
	_, _ = fmt.Fprintf(w, "%s → %d funciones cambiadas en %s (grafo %s)\n", r.Module, len(r.Changed), r.Dep, r.Algo)
	for _, c := range r.Changed {
		_, _ = fmt.Fprintf(w, "  %-10s %s\n", c.Kind, c.Symbol)
	}
	_, _ = fmt.Fprintf(w, "\npaquetes por riesgo:\n  %-28s %7s %9s %6s\n", "paquete", "riesgo", "en riesgo", "churn")
	for _, p := range r.Packages {
		_, _ = fmt.Fprintf(w, "  %-28s %7.2f %5d/%-3d %6.2f\n", short(r.Module, p.Pkg), p.Score, p.AtRisk, p.Tests, p.Churn)
	}
	_, _ = fmt.Fprintln(w, "\ntests por riesgo:")
	shown := 0
	for _, t := range r.Tests {
		if t.Score == 0 || shown == top {
			break
		}
		shown++
		_, _ = fmt.Fprintf(w, "  %6.2f  %s\n", t.Score, short(r.Module, t.Test.ID))
		if len(t.Hits) > 0 {
			_, _ = fmt.Fprintf(w, "          %s\n", short(r.Module, strings.Join(t.Hits[0].Path, " → ")))
		}
	}
	if shown == 0 {
		_, _ = fmt.Fprintln(w, "  ningún test alcanza código cambiado")
	}
}

func printVerify(w io.Writer, v *app.Verification) {
	e := v.Evaluation
	_, _ = fmt.Fprintf(w, "\nverificación con la versión nueva: %d de %d tests rotos\n", e.Broken, e.Tests)
	for _, b := range v.Broken {
		_, _ = fmt.Fprintf(w, "  ROTO %s\n", short(v.Module, b))
	}
	_, _ = fmt.Fprintf(w, "rotos con riesgo > 0: %d de %d; tests con riesgo > 0: %d\n", e.BrokenAtRisk, e.Broken, e.AtRisk)
	_, _ = fmt.Fprintf(w, "Spearman por paquete: %.3f   por test: %.3f\n", e.PackageSpearman, e.TestSpearman)
}

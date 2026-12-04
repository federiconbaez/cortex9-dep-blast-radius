// Package ssagraph construye el grafo de llamadas con go/packages, SSA y VTA (o CHA, para comparar).
package ssagraph

import (
	"fmt"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

// Builder implementa ports.CallGraph.
type Builder struct{}

var _ ports.CallGraph = Builder{}

const mode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
	packages.NeedTypesInfo | packages.NeedDeps | packages.NeedImports | packages.NeedModule

// Build carga los paquetes (con sus tests), construye SSA y el grafo de llamadas.
func (Builder) Build(dir string, patterns []string, algo string) (*ports.Program, error) {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	cfg := &packages.Config{Mode: mode, Dir: dir, Tests: true}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}
	var errs []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			errs = append(errs, e.Error())
		}
	})
	if len(errs) > 0 {
		return nil, fmt.Errorf("no compila: %s", strings.Join(errs, "; "))
	}
	module := ""
	for _, p := range pkgs {
		if p.Module != nil {
			module = p.Module.Path
			break
		}
	}
	if module == "" {
		return nil, fmt.Errorf("%s no está dentro de un módulo de Go", dir)
	}
	prog, _ := ssautil.AllPackages(pkgs, ssa.InstantiateGenerics)
	prog.Build()
	funcs := ssautil.AllFunctions(prog)

	var cg *callgraph.Graph
	switch algo {
	case "", "vta":
		cg = vta.CallGraph(funcs, cha.CallGraph(prog))
	case "cha":
		cg = cha.CallGraph(prog)
	default:
		return nil, fmt.Errorf("algoritmo desconocido %q (vta o cha)", algo)
	}

	g := blast.Graph{}
	add := func(from, to string) {
		if from != to {
			g[from] = append(g[from], to)
		}
	}
	for fn, node := range cg.Nodes {
		if fn == nil {
			continue
		}
		for _, e := range node.Out {
			if e.Callee.Func != nil {
				add(fn.String(), e.Callee.Func.String())
			}
		}
	}
	// Crear un closure cuenta como poder ejecutarlo: t.Run, sort.Slice y goroutines lo llaman por dentro.
	for fn := range funcs {
		for _, anon := range fn.AnonFuncs {
			add(fn.String(), anon.String())
		}
	}
	for k, v := range g {
		g[k] = dedup(v)
	}

	seen := map[string]bool{}
	var tests []blast.Test
	for fn := range funcs {
		if !isTest(prog, fn) {
			continue
		}
		pkg := strings.TrimSuffix(fn.Pkg.Pkg.Path(), "_test")
		if pkg != module && !strings.HasPrefix(pkg, module+"/") {
			continue
		}
		id := pkg + "." + fn.Name()
		if !seen[id] {
			seen[id] = true
			t := blast.Test{ID: id, Pkg: pkg}
			if node := fn.String(); node != id {
				t.Node = node
			}
			tests = append(tests, t)
		}
	}
	return &ports.Program{Module: module, Graph: g, Tests: tests}, nil
}

func dedup(xs []string) []string {
	seen := map[string]bool{}
	out := xs[:0]
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// isTest reconoce func TestXxx(*testing.T) declarada en un archivo _test.go.
func isTest(prog *ssa.Program, fn *ssa.Function) bool {
	if fn.Pkg == nil || fn.Parent() != nil || fn.Signature.Recv() != nil || !strings.HasPrefix(fn.Name(), "Test") {
		return false
	}
	if rest := fn.Name()[4:]; rest != "" {
		if r, _ := utf8.DecodeRuneInString(rest); unicode.IsLower(r) {
			return false
		}
	}
	if !strings.HasSuffix(prog.Fset.Position(fn.Pos()).Filename, "_test.go") {
		return false
	}
	params := fn.Signature.Params()
	if params.Len() != 1 {
		return false
	}
	ptr, ok := params.At(0).Type().(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "testing" && named.Obj().Name() == "T"
}

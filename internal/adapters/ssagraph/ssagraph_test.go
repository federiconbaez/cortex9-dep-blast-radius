package ssagraph

import (
	"sync"
	"testing"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

var (
	mu    sync.Mutex
	built = map[string]*ports.Program{}
)

func program(t *testing.T, algo string) *ports.Program {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
	if p, ok := built[algo]; ok {
		return p
	}
	p, err := Builder{}.Build("../../../examples/shop", nil, algo)
	if err != nil {
		t.Fatal(err)
	}
	built[algo] = p
	return p
}

func reaches(t *testing.T, algo, test, target string) bool {
	t.Helper()
	p := program(t, algo)
	if p.Module != "example.com/shop" || len(p.Tests) != 36 {
		t.Fatalf("módulo %q, %d tests", p.Module, len(p.Tests))
	}
	for _, tt := range p.Tests {
		if tt.ID == test {
			return len(blast.Reach(p.Graph, tt.ID, map[string]blast.ChangeKind{target: blast.Modified})) > 0
		}
	}
	t.Fatalf("no encontré %s", test)
	return false
}

func TestVTAResolvesInterfaceCallsPrecisely(t *testing.T) {
	const csv, format = "example.com/shop/report.TestCSVReport", "example.com/money.Format"
	if reaches(t, "vta", csv, format) {
		t.Fatal("VTA: el test de CSV solo usa CSV.Render, que no formatea importes")
	}
	if !reaches(t, "cha", csv, format) {
		t.Fatal("CHA: cualquier Render es posible, incluido Text.Render")
	}
}

func TestReachesThroughDependencyInternals(t *testing.T) {
	// catalog solo llama a money.Parse, que no cambió; pero Parse llama a Round, que sí.
	if !reaches(t, "vta", "example.com/shop/catalog.TestParseLine", "example.com/money.Round") {
		t.Fatal("Parse → Round")
	}
	if reaches(t, "vta", "example.com/shop/search.TestSingleWord", "example.com/money.Round") {
		t.Fatal("search no usa money")
	}
}

func TestClosuresCountAsCalled(t *testing.T) {
	// cart.TestTotalWithPercentDiscount → Total → pricing.Chain → Discount.Apply → Percent
	if !reaches(t, "vta", "example.com/shop/cart.TestTotalWithPercentDiscount", "example.com/money.Percent") {
		t.Fatal("cart → pricing → money")
	}
}

func TestUnknownAlgoAndBadDir(t *testing.T) {
	if _, err := (Builder{}).Build("../../../examples/shop", nil, "rta"); err == nil {
		t.Fatal("algoritmo desconocido")
	}
	if _, err := (Builder{}).Build(t.TempDir(), nil, "vta"); err == nil {
		t.Fatal("fuera de un módulo")
	}
}

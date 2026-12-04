package invoice

import (
	"strings"
	"testing"
)

var inv = Invoice{Number: 42, Lines: []Line{{"Yerba", 199990}, {"Mate", 2550}}}

func TestTotal(t *testing.T) {
	if inv.Total() != 202540 {
		t.Fatal(inv.Total())
	}
}

func TestRenderHasTotalLine(t *testing.T) {
	if !strings.Contains(inv.Render(), "$2,025.40") {
		t.Fatal(inv.Render())
	}
}

func TestRenderHeader(t *testing.T) {
	if !strings.HasPrefix(inv.Render(), "Factura 000042\n") {
		t.Fatal(inv.Render())
	}
}

func TestSummary(t *testing.T) {
	if got := inv.Summary(); got != "#42: $2,025.40" {
		t.Fatal(got)
	}
}

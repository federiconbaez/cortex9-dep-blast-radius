// Package report genera reportes de ventas en distintos formatos.
package report

import (
	"fmt"
	"strings"

	"example.com/money"
	"example.com/shop/invoice"
)

// Renderer escribe un reporte.
type Renderer interface {
	Render([]invoice.Invoice) string
}

// Text es un reporte legible con importes formateados.
type Text struct{}

// Render implementa Renderer.
func (Text) Render(invs []invoice.Invoice) string {
	var lines []string
	for _, inv := range invs {
		lines = append(lines, inv.Summary())
	}
	var all []money.Amount
	for _, inv := range invs {
		all = append(all, inv.Total())
	}
	lines = append(lines, "total: "+money.Format(money.Add(all...)))
	return strings.Join(lines, "\n")
}

// CSV es un reporte para planillas, con centavos crudos.
type CSV struct{}

// Render implementa Renderer.
func (CSV) Render(invs []invoice.Invoice) string {
	var b strings.Builder
	b.WriteString("numero,centavos\n")
	for _, inv := range invs {
		fmt.Fprintf(&b, "%d,%d\n", inv.Number, inv.Total())
	}
	return b.String()
}

// Build elige el formato por nombre.
func Build(format string, invs []invoice.Invoice) string {
	var r Renderer = Text{}
	if format == "csv" {
		r = CSV{}
	}
	return r.Render(invs)
}

// Package invoice arma el texto de una factura.
package invoice

import (
	"fmt"
	"strings"

	"example.com/money"
)

// Line es una línea de la factura.
type Line struct {
	Desc  string
	Total money.Amount
}

// Invoice es una factura.
type Invoice struct {
	Number int
	Lines  []Line
}

// Total suma las líneas.
func (inv Invoice) Total() money.Amount {
	var xs []money.Amount
	for _, l := range inv.Lines {
		xs = append(xs, l.Total)
	}
	return money.Add(xs...)
}

// Render devuelve el texto de la factura.
func (inv Invoice) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Factura %06d\n", inv.Number)
	for _, l := range inv.Lines {
		fmt.Fprintf(&b, "%-20s %12s\n", l.Desc, money.Format(l.Total))
	}
	fmt.Fprintf(&b, "%-20s %12s\n", "TOTAL", money.Format(inv.Total()))
	return b.String()
}

// Summary es una línea corta para listados.
func (inv Invoice) Summary() string {
	return fmt.Sprintf("#%d: %s", inv.Number, money.Format(inv.Total()))
}

// Package tax calcula impuestos.
package tax

import "example.com/money"

// VAT es el IVA general.
const VAT = 21.0

// Of devuelve el impuesto de un importe neto.
func Of(net money.Amount, rate float64) money.Amount { return money.Percent(net, rate) }

// Gross devuelve neto más IVA.
func Gross(net money.Amount) money.Amount { return money.Add(net, Of(net, VAT)) }

// Exempt dice si una categoría está exenta.
func Exempt(category string) bool { return category == "libros" || category == "alimentos-basicos" }

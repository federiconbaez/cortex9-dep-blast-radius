// Package pricing aplica descuentos e impuestos a precios.
package pricing

import "example.com/money"

// Rule es una regla de precio.
type Rule interface {
	Apply(money.Amount) money.Amount
}

// Discount descuenta un porcentaje.
type Discount struct{ Pct float64 }

// Apply aplica el descuento.
func (d Discount) Apply(a money.Amount) money.Amount { return a - money.Percent(a, d.Pct) }

// Fixed resta un importe fijo sin bajar de cero.
type Fixed struct{ Off money.Amount }

// Apply aplica el descuento fijo.
func (f Fixed) Apply(a money.Amount) money.Amount {
	if a < f.Off {
		return 0
	}
	return a - f.Off
}

// HalfCentPromo divide el precio por la mitad con redondeo.
type HalfCentPromo struct{}

// Apply aplica la promo.
func (HalfCentPromo) Apply(a money.Amount) money.Amount { return money.Round(float64(a) / 2) }

// Chain aplica reglas en orden.
func Chain(a money.Amount, rules ...Rule) money.Amount {
	for _, r := range rules {
		a = r.Apply(a)
	}
	return a
}

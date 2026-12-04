// Package fx convierte precios entre monedas.
package fx

import (
	"fmt"

	"example.com/money"
)

// Rates son cotizaciones respecto de la moneda base.
type Rates map[string]float64

// To convierte un importe a otra moneda.
func (r Rates) To(a money.Amount, cur string) (money.Amount, error) {
	rate, ok := r[cur]
	if !ok {
		return 0, fmt.Errorf("sin cotización para %s", cur)
	}
	return money.Convert(a, rate), nil
}

// Known lista las monedas con cotización.
func (r Rates) Known() int { return len(r) }

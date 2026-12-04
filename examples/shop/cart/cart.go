// Package cart suma ítems y aplica reglas de precio.
package cart

import (
	"example.com/money"
	"example.com/shop/pricing"
)

// Item es una línea del carrito.
type Item struct {
	Price money.Amount
	Qty   int
}

// Cart es un carrito.
type Cart struct {
	Items []Item
	Rules []pricing.Rule
}

// Subtotal suma precio por cantidad.
func (c Cart) Subtotal() money.Amount {
	var parts []money.Amount
	for _, it := range c.Items {
		parts = append(parts, it.Price*money.Amount(it.Qty))
	}
	return money.Add(parts...)
}

// Total aplica las reglas al subtotal.
func (c Cart) Total() money.Amount { return pricing.Chain(c.Subtotal(), c.Rules...) }

// Count cuenta unidades.
func (c Cart) Count() int {
	n := 0
	for _, it := range c.Items {
		n += it.Qty
	}
	return n
}

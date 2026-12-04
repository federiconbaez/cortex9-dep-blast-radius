package cart

import (
	"testing"

	"example.com/shop/pricing"
)

func TestSubtotal(t *testing.T) {
	c := Cart{Items: []Item{{Price: 250, Qty: 2}, {Price: 100, Qty: 1}}}
	if c.Subtotal() != 600 || c.Count() != 3 {
		t.Fatal(c.Subtotal(), c.Count())
	}
}

func TestTotalWithFixedDiscount(t *testing.T) {
	c := Cart{Items: []Item{{Price: 1000, Qty: 1}}, Rules: []pricing.Rule{pricing.Fixed{Off: 150}}}
	if c.Total() != 850 {
		t.Fatal(c.Total())
	}
}

func TestTotalWithPercentDiscount(t *testing.T) {
	c := Cart{Items: []Item{{Price: 333, Qty: 3}}, Rules: []pricing.Rule{pricing.Discount{Pct: 50}}}
	// 50 % de 999 = 499,5
	if c.Total() != 499 {
		t.Fatal(c.Total())
	}
}

func TestEmptyCart(t *testing.T) {
	if (Cart{}).Total() != 0 {
		t.Fatal("vacío")
	}
}

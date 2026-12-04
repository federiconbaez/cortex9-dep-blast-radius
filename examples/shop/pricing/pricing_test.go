package pricing

import "testing"

func TestDiscountTenPercent(t *testing.T) {
	if got := (Discount{Pct: 10}).Apply(1000); got != 900 {
		t.Fatal(got)
	}
}

func TestDiscountRoundsHalfCent(t *testing.T) {
	// 15 % de 1010 = 151,5 centavos
	if got := (Discount{Pct: 15}).Apply(1010); got != 858 {
		t.Fatal(got)
	}
}

func TestFixedNeverNegative(t *testing.T) {
	if got := (Fixed{Off: 500}).Apply(300); got != 0 {
		t.Fatal(got)
	}
}

func TestHalfPromoOddPrice(t *testing.T) {
	if got := (HalfCentPromo{}).Apply(1001); got != 501 {
		t.Fatal(got)
	}
}

func TestChain(t *testing.T) {
	if got := Chain(2000, Fixed{Off: 100}, Fixed{Off: 400}); got != 1500 {
		t.Fatal(got)
	}
}

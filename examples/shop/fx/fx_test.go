package fx

import "testing"

var rates = Rates{"USD": 0.00105, "UYU": 0.0421}

func TestToUSD(t *testing.T) {
	// 100 000 centavos * 0,00105 = 105 exactos
	got, err := rates.To(100000, "USD")
	if err != nil || got != 105 {
		t.Fatal(got, err)
	}
}

func TestToUYUTruncates(t *testing.T) {
	// 99 999 * 0,0421 = 4209,96: se trunca a 4209
	got, _ := rates.To(99999, "UYU")
	if got != 4209 {
		t.Fatal(got)
	}
}

func TestUnknownCurrency(t *testing.T) {
	if _, err := rates.To(1, "EUR"); err == nil {
		t.Fatal("EUR no existe")
	}
}

func TestKnown(t *testing.T) {
	if rates.Known() != 2 {
		t.Fatal(rates.Known())
	}
}

package tax

import "testing"

func TestVATOnRoundAmount(t *testing.T) {
	if Of(10000, VAT) != 2100 {
		t.Fatal(Of(10000, VAT))
	}
}

func TestGross(t *testing.T) {
	if Gross(1000) != 1210 {
		t.Fatal(Gross(1000))
	}
}

func TestExempt(t *testing.T) {
	if !Exempt("libros") || Exempt("electrónica") {
		t.Fatal("exentos")
	}
}

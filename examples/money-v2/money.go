// Package money maneja importes en centavos (versión 2).
package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Amount es un importe en centavos.
type Amount int64

// Round redondea centavos fraccionarios al par más cercano (redondeo bancario).
func Round(cents float64) Amount { return Amount(math.RoundToEven(cents)) }

// Add suma importes.
func Add(xs ...Amount) Amount {
	var s Amount
	for _, x := range xs {
		s += x
	}
	return s
}

// Percent devuelve p % de a, redondeado.
func Percent(a Amount, p float64) Amount {
	frac := p / 100
	return Round(float64(a) * frac)
}

// Format escribe el importe con la convención local: $ 1.234,50.
func Format(a Amount) string {
	neg := a < 0
	if neg {
		a = -a
	}
	units := strconv.FormatInt(int64(a)/100, 10)
	var b strings.Builder
	for i, r := range units {
		if i > 0 && (len(units)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	s := fmt.Sprintf("$ %s,%02d", b.String(), int64(a)%100)
	if neg {
		return "-" + s
	}
	return s
}

// Parse lee "1234.50" o "1234" como importe.
func Parse(s string) (Amount, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("importe inválido %q", s)
	}
	return Round(f * 100), nil
}

// Convert convierte con una cotización, redondeando en vez de truncar.
func Convert(a Amount, rate float64) Amount { return Round(float64(a) * rate) }

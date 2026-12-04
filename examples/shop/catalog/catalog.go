// Package catalog carga productos desde líneas "sku;nombre;precio".
package catalog

import (
	"fmt"
	"strings"

	"example.com/money"
)

// Product es un producto del catálogo.
type Product struct {
	SKU   string
	Name  string
	Price money.Amount
}

// ParseLine lee una línea del catálogo.
func ParseLine(line string) (Product, error) {
	parts := strings.Split(line, ";")
	if len(parts) != 3 {
		return Product{}, fmt.Errorf("línea inválida: %q", line)
	}
	p, err := money.Parse(parts[2])
	if err != nil {
		return Product{}, err
	}
	return Product{SKU: parts[0], Name: parts[1], Price: p}, nil
}

// Load lee varias líneas e ignora las vacías.
func Load(src string) ([]Product, error) {
	var out []Product
	for _, l := range strings.Split(src, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		p, err := ParseLine(l)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

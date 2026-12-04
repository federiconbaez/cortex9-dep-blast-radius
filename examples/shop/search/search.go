// Package search busca productos por palabras.
package search

import (
	"sort"
	"strings"
)

// Index es un índice invertido de palabras a SKUs.
type Index map[string][]string

// Build indexa nombres por SKU.
func Build(names map[string]string) Index {
	idx := Index{}
	for sku, name := range names {
		for _, w := range strings.Fields(strings.ToLower(name)) {
			idx[w] = append(idx[w], sku)
		}
	}
	for w := range idx {
		sort.Strings(idx[w])
	}
	return idx
}

// Query devuelve los SKUs que tienen todas las palabras.
func (idx Index) Query(q string) []string {
	var out []string
	for i, w := range strings.Fields(strings.ToLower(q)) {
		if i == 0 {
			out = append(out, idx[w]...)
			continue
		}
		keep := map[string]bool{}
		for _, s := range idx[w] {
			keep[s] = true
		}
		var next []string
		for _, s := range out {
			if keep[s] {
				next = append(next, s)
			}
		}
		out = next
	}
	return out
}

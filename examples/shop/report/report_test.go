package report

import (
	"strings"
	"testing"

	"example.com/shop/invoice"
)

var invs = []invoice.Invoice{
	{Number: 1, Lines: []invoice.Line{{"a", 100050}}},
	{Number: 2, Lines: []invoice.Line{{"b", 250}}},
}

func TestTextReportTotal(t *testing.T) {
	if got := (Text{}).Render(invs); !strings.HasSuffix(got, "total: $1,003.00") {
		t.Fatal(got)
	}
}

func TestTextReportLines(t *testing.T) {
	if got := (Text{}).Render(invs); !strings.HasPrefix(got, "#1: $1,000.50\n#2: $2.50") {
		t.Fatal(got)
	}
}

func TestCSVReport(t *testing.T) {
	var r Renderer = CSV{}
	if got := r.Render(invs); got != "numero,centavos\n1,100050\n2,250\n" {
		t.Fatal(got)
	}
}

func TestCSVHeader(t *testing.T) {
	var r Renderer = CSV{}
	if !strings.HasPrefix(r.Render(nil), "numero,centavos") {
		t.Fatal("cabecera")
	}
}

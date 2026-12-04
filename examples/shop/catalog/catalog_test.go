package catalog

import "testing"

func TestParseLine(t *testing.T) {
	p, err := ParseLine("A1;Yerba;1999.90")
	if err != nil || p.SKU != "A1" || p.Price != 199990 {
		t.Fatal(p, err)
	}
}

func TestParseLineRejectsBadInput(t *testing.T) {
	if _, err := ParseLine("A1;Yerba"); err == nil {
		t.Fatal("faltan campos")
	}
	if _, err := ParseLine("A1;Yerba;caro"); err == nil {
		t.Fatal("precio inválido")
	}
}

func TestLoadSkipsBlankLines(t *testing.T) {
	ps, err := Load("A1;Yerba;10\n\nB2;Mate;25.5\n")
	if err != nil || len(ps) != 2 || ps[1].Price != 2550 {
		t.Fatal(ps, err)
	}
}

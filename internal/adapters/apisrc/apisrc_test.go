package apisrc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintsMoneyVersions(t *testing.T) {
	v1, err := Source{}.Fingerprints("../../../examples/money-v1", "example.com/money")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := Source{}.Fingerprints("../../../examples/money-v2", "example.com/money")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"example.com/money.Round", "example.com/money.Format", "example.com/money.Add"} {
		if _, ok := v1[s]; !ok {
			t.Fatalf("falta %s en %v", s, v1)
		}
	}
	if v1["example.com/money.Add"] != v2["example.com/money.Add"] {
		t.Fatal("Add no cambió")
	}
	if v1["example.com/money.Parse"].Hash != v2["example.com/money.Parse"].Hash {
		t.Fatal("Parse no cambió (solo su comentario es igual)")
	}
	p1, p2 := v1["example.com/money.Percent"], v2["example.com/money.Percent"]
	if p1.Hash == p2.Hash || p1.Behavior != p2.Behavior {
		t.Fatalf("Percent es un refactor:\n%s\n%s", p1.Behavior, p2.Behavior)
	}
	r1, r2 := v1["example.com/money.Round"], v2["example.com/money.Round"]
	if r1.Behavior == r2.Behavior {
		t.Fatal("Round cambió de comportamiento")
	}
}

func TestNamesMatchSSAAndIgnoreCommentsAndFormatting(t *testing.T) {
	dir := t.TempDir()
	write := func(src string) map[string]string {
		_ = os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
		if err := os.WriteFile(filepath.Join(dir, "sub", "x.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		fp, err := Source{}.Fingerprints(dir, "ex.com/m")
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for k, v := range fp {
			out[k] = v.Hash
		}
		return out
	}
	a := write("package sub\ntype T struct{}\ntype L[E any] []E\nfunc F() int { return 1 }\nfunc (T) V() {}\nfunc (*T) P() {}\nfunc (l *L[E]) Push(e E) { *l = append(*l, e) }\n")
	for _, s := range []string{"ex.com/m/sub.F", "(ex.com/m/sub.T).V", "(*ex.com/m/sub.T).P", "(*ex.com/m/sub.L[E]).Push"} {
		if _, ok := a[s]; !ok {
			t.Fatalf("falta %s en %v", s, a)
		}
	}
	b := write("package sub\ntype T struct{}\ntype L[E any] []E\n// F devuelve uno.\nfunc F() int {\n\treturn 1 // siempre\n}\nfunc (T) V() {}\nfunc (*T) P() {}\nfunc (l *L[E]) Push(e E) { *l = append(*l, e) }\n")
	if a["ex.com/m/sub.F"] != b["ex.com/m/sub.F"] {
		t.Fatal("comentarios y formato no son cambios")
	}
	if _, err := (Source{}).Fingerprints(filepath.Join(dir, "no-existe"), "x"); err == nil {
		t.Fatal("directorio inexistente")
	}
}

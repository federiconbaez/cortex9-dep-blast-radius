package gomod

import (
	"path/filepath"
	"testing"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
)

func TestParseEventsCountsTopLevelFailsAndBuildFailures(t *testing.T) {
	out := []byte(`{"Action":"run","Package":"m/a","Test":"TestOK"}
{"Action":"pass","Package":"m/a","Test":"TestOK"}
{"Action":"run","Package":"m/a","Test":"TestBad"}
{"Action":"fail","Package":"m/a","Test":"TestBad/sub"}
{"Action":"fail","Package":"m/a","Test":"TestBad"}
{"Action":"fail","Package":"m/a"}
no es json
{"Action":"fail","Package":"m/b"}
{"Action":"pass","Package":"m/c"}
`)
	known := []blast.Test{{ID: "m/a.TestOK", Pkg: "m/a"}, {ID: "m/b.TestX", Pkg: "m/b"}, {ID: "m/b.TestY", Pkg: "m/b"}, {ID: "m/c.TestZ", Pkg: "m/c"}}
	got := parseEvents(out, known)
	want := map[string]bool{"m/a.TestBad": true, "m/b.TestX": true, "m/b.TestY": true}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for k := range want {
		if !got[k] {
			t.Fatalf("falta %s en %v", k, got)
		}
	}
}

func TestDirResolvesReplaceAndRunTestsUsesNewVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("corre go test sobre el ejemplo")
	}
	shop := "../../../examples/shop"
	dir, err := Go{}.Dir(shop, "example.com/money")
	if err != nil || filepath.Base(dir) != "money-v1" {
		t.Fatal(dir, err)
	}
	broken, err := Go{}.RunTests(shop, "example.com/money", "../../../examples/money-v2", []string{"./invoice", "./search"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !broken["example.com/shop/invoice.TestSummary"] || len(broken) != 2 {
		t.Fatalf("%v", broken)
	}
}

func TestResolve(t *testing.T) {
	if d, err := Resolve(".", "x", "../../../examples/money-v2"); err != nil || filepath.Base(d) != "money-v2" {
		t.Fatal(d, err)
	}
	if _, err := Resolve(".", "x", "no-es-nada"); err == nil {
		t.Fatal("ni directorio ni versión")
	}
}

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/app"
)

func cli(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

const shop, v2 = "../../examples/shop", "../../examples/money-v2"

func TestRankTextAndJSON(t *testing.T) {
	code, out, errs := cli("rank", "-dir", shop, "-dep", "example.com/money", "-new", v2, "-churn", "none")
	if code != 0 {
		t.Fatal(code, errs)
	}
	for _, want := range []string{"4 funciones cambiadas", "refactor   example.com/money.Percent", "paquetes por riesgo", "invoice.TestSummary"} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en\n%s", want, out)
		}
	}
	code, out, _ = cli("rank", "-json", "-dir", shop, "-dep", "example.com/money", "-new", v2, "-churn", "none")
	var r app.Result
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != 0 || len(r.Packages) != 10 {
		t.Fatal(err, code)
	}
	if code, _, _ := cli("rank", "-fail-above", "0.4", "-dir", shop, "-dep", "example.com/money", "-new", v2, "-churn", "none"); code != 1 {
		t.Fatal("hay tests con riesgo > 0.4")
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"nada"}, {"rank"}, {"rank", "-dep", "x"}, {"verify", "-new", "y"}} {
		if code, _, _ := cli(args...); code != 2 {
			t.Fatalf("%v: %d", args, code)
		}
	}
	if code, _, errs := cli("rank", "-dir", shop, "-dep", "example.com/money", "-new", "v9.9.9-no"); code != 2 || errs == "" {
		t.Fatal("versión que no se puede descargar")
	}
	if code, out, _ := cli("--help"); code != 0 || !strings.Contains(out, "blast verify") {
		t.Fatal("ayuda")
	}
}

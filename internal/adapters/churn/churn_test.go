package churn

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileAndNone(t *testing.T) {
	p := filepath.Join(t.TempDir(), "numstat.txt")
	_ = os.WriteFile(p, []byte("3\t1\tinvoice/invoice.go\n"), 0o644)
	f, err := File{Path: p}.Files("")
	if err != nil || f["invoice/invoice.go"] != 4 {
		t.Fatal(f, err)
	}
	if _, err := (File{Path: p + ".no"}).Files(""); err == nil {
		t.Fatal("archivo inexistente")
	}
	if n, _ := (None{}).Files(""); len(n) != 0 {
		t.Fatal(n)
	}
}

func TestGitOutsideRepoFails(t *testing.T) {
	if _, err := (Git{}).Files(t.TempDir()); err == nil {
		t.Fatal("fuera de un repo git")
	}
}

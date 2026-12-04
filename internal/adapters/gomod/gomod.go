// Package gomod resuelve versiones de módulos y corre los tests con una versión reemplazada, sin tocar el go.mod
// del usuario (usa -modfile en un directorio temporal).
package gomod

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

// Go implementa ports.ModGraph con el comando go.
type Go struct{}

var _ ports.ModGraph = Go{}

func goJSON(dir string, v any, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return json.Unmarshal(out, v)
}

// Dir devuelve el directorio de la versión de dep que usa el módulo (incluido un replace local).
func (Go) Dir(moduleDir, dep string) (string, error) {
	var m struct {
		Dir     string
		Replace *struct{ Dir string }
	}
	if err := goJSON(moduleDir, &m, "list", "-m", "-json", dep); err != nil {
		return "", err
	}
	if m.Replace != nil && m.Replace.Dir != "" {
		return m.Replace.Dir, nil
	}
	if m.Dir == "" {
		return "", fmt.Errorf("%s no está descargado (go mod download %s)", dep, dep)
	}
	return m.Dir, nil
}

// Resolve acepta un directorio o una versión (v1.2.3): la descarga al caché de módulos y devuelve su Dir.
func Resolve(moduleDir, dep, spec string) (string, error) {
	if st, err := os.Stat(spec); err == nil && st.IsDir() {
		return filepath.Abs(spec)
	}
	if !strings.HasPrefix(spec, "v") {
		return "", fmt.Errorf("%q no es un directorio ni una versión", spec)
	}
	var m struct{ Dir, Error string }
	if err := goJSON(moduleDir, &m, "mod", "download", "-json", dep+"@"+spec); err != nil {
		return "", err
	}
	if m.Error != "" {
		return "", fmt.Errorf("%s@%s: %s", dep, spec, m.Error)
	}
	return m.Dir, nil
}

type event struct {
	Action, Package, Test string
}

// RunTests corre go test -json con dep reemplazada por newDir.
func (Go) RunTests(moduleDir, dep, newDir string, patterns []string, known []blast.Test) (map[string]bool, error) {
	tmp, err := os.MkdirTemp("", "blast-modfile-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	mod, err := os.ReadFile(filepath.Join(moduleDir, "go.mod"))
	if err != nil {
		return nil, err
	}
	alt := filepath.Join(tmp, "go.mod")
	if err := os.WriteFile(alt, mod, 0o644); err != nil {
		return nil, err
	}
	if sum, err := os.ReadFile(filepath.Join(moduleDir, "go.sum")); err == nil {
		if err := os.WriteFile(filepath.Join(tmp, "go.sum"), sum, 0o644); err != nil {
			return nil, err
		}
	}
	abs, err := filepath.Abs(newDir)
	if err != nil {
		return nil, err
	}
	edit := exec.Command("go", "mod", "edit", "-modfile="+alt, "-replace="+dep+"="+abs)
	edit.Dir = moduleDir
	if out, err := edit.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go mod edit: %v: %s", err, out)
	}
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	cmd := exec.Command("go", append([]string{"test", "-json", "-count=1", "-modfile=" + alt}, patterns...)...)
	cmd.Dir = moduleDir
	out, _ := cmd.Output() // exit 1 cuando falla algún test: es lo esperado
	return parseEvents(out, known), nil
}

func parseEvents(out []byte, known []blast.Test) map[string]bool {
	broken := map[string]bool{}
	ran := map[string]bool{}
	failedPkg := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		var e event
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		pkg := strings.TrimSuffix(e.Package, "_test")
		if e.Test != "" {
			ran[pkg] = true
			if e.Action == "fail" && !strings.Contains(e.Test, "/") {
				broken[e.Package+"."+e.Test] = true
			}
			continue
		}
		if e.Action == "fail" {
			failedPkg[pkg] = true
		}
	}
	// Un paquete que falló sin correr ningún test no compiló: todos sus tests están rotos.
	for _, t := range known {
		if failedPkg[t.Pkg] && !ran[t.Pkg] {
			broken[t.ID] = true
		}
	}
	return broken
}

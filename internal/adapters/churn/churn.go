// Package churn lee el historial de cambios por archivo: de git en vivo o de un numstat guardado.
package churn

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

// Git corre `git log --numstat` en el directorio del módulo (rutas relativas a él).
type Git struct{ Since string }

// File lee la salida de `git log --numstat --format=` guardada en un archivo.
type File struct{ Path string }

// None no aporta historial.
type None struct{}

var (
	_ ports.Churn = Git{}
	_ ports.Churn = File{}
	_ ports.Churn = None{}
)

// Files implementa ports.Churn.
func (g Git) Files(dir string) (map[string]float64, error) {
	args := []string{"log", "--numstat", "--format=", "--relative", "--no-renames"}
	if g.Since != "" {
		args = append(args, "--since="+g.Since)
	}
	cmd := exec.Command("git", append(args, "--", ".")...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log en %s: %w", dir, err)
	}
	return blast.ParseNumstat(string(out)), nil
}

// Files implementa ports.Churn.
func (f File) Files(string) (map[string]float64, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, err
	}
	return blast.ParseNumstat(string(data)), nil
}

// Files implementa ports.Churn.
func (None) Files(string) (map[string]float64, error) { return map[string]float64{}, nil }

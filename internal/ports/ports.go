// Package ports define lo que el dominio necesita del mundo: el grafo de llamadas, las versiones de la
// dependencia, el historial y la corrida real de tests.
package ports

import "github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"

// Program es el grafo de llamadas del módulo con sus tests.
type Program struct {
	Module string      // module path del módulo analizado
	Graph  blast.Graph // funciones SSA por nombre (RelString) → callees
	Tests  []blast.Test
}

// CallGraph construye el grafo de llamadas de los paquetes que coinciden con los patrones.
type CallGraph interface {
	Build(dir string, patterns []string, algo string) (*Program, error)
}

// APISource devuelve una huella por función o método de una versión de la dependencia (dir con su código),
// con los nombres en el mismo formato que el grafo.
type APISource interface {
	Fingerprints(dir, modulePath string) (map[string]blast.Fingerprint, error)
}

// ModGraph resuelve versiones de módulos y corre los tests con otra versión de la dependencia.
type ModGraph interface {
	// Dir devuelve el directorio de la versión que el módulo usa hoy de dep.
	Dir(moduleDir, dep string) (string, error)
	// RunTests corre los tests con dep reemplazada por newDir y devuelve los IDs (pkg.TestX) que fallaron.
	// knownTests sirve para atribuir fallas de compilación: todos los tests del paquete cuentan como rotos.
	RunTests(moduleDir, dep, newDir string, patterns []string, knownTests []blast.Test) (map[string]bool, error)
}

// Churn devuelve líneas cambiadas por archivo, relativas a la raíz del módulo.
type Churn interface {
	Files(moduleDir string) (map[string]float64, error)
}

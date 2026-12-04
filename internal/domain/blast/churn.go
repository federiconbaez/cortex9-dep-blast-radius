package blast

import (
	"path"
	"strconv"
	"strings"
)

// ParseNumstat suma líneas agregadas + borradas por archivo de la salida de `git log --numstat --format=`.
// Las líneas binarias ("-\t-\t...") y las que no tienen el formato se ignoran.
func ParseNumstat(out string) map[string]float64 {
	files := map[string]float64{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			continue
		}
		add, err1 := strconv.Atoi(f[0])
		del, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		name := f[2]
		if i := strings.Index(name, " => "); i >= 0 { // renombre: se cuenta en el destino
			name = renameTarget(name)
		}
		files[name] += float64(add + del)
	}
	return files
}

func renameTarget(s string) string {
	if l, r := strings.Index(s, "{"), strings.Index(s, "}"); l >= 0 && r > l {
		inner := s[l+1 : r]
		_, to, _ := strings.Cut(inner, " => ")
		return path.Clean(s[:l] + to + s[r+1:])
	}
	_, to, _ := strings.Cut(s, " => ")
	return to
}

// ChurnByPackage agrupa el churn por paquete: modulePath + directorio del archivo (relativo a la raíz del
// módulo). Los archivos _test.go cuentan para su paquete.
func ChurnByPackage(modulePath string, files map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for f, v := range files {
		if !strings.HasSuffix(f, ".go") {
			continue
		}
		dir := path.Dir(f)
		pkg := modulePath
		if dir != "." {
			pkg = modulePath + "/" + dir
		}
		out[pkg] += v
	}
	return out
}

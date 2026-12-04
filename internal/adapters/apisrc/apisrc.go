// Package apisrc calcula una huella por función y método del código fuente de una versión de un módulo.
package apisrc

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/domain/blast"
	"github.com/federiconbaez/cortex9-dep-blast-radius/internal/ports"
)

// Source implementa ports.APISource.
type Source struct{}

var _ ports.APISource = Source{}

// Fingerprints recorre dir (sin tests, testdata ni vendor) y devuelve símbolo → huella. El hash es sobre la
// secuencia de tokens de la declaración sin comentarios (así un gofmt o un comentario nuevo no cuentan como
// cambio).
// Los nombres siguen el formato de ssa.Function.String(): pkg.F, (pkg.T).M, (*pkg.T).M.
func (Source) Fingerprints(dir, modulePath string) (map[string]blast.Fingerprint, error) {
	out := map[string]blast.Fingerprint{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			n := d.Name()
			if p != dir && (n == "testdata" || n == "vendor" || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(dir, filepath.Dir(p))
		pkg := modulePath
		if rel != "." {
			pkg = path.Join(modulePath, filepath.ToSlash(rel))
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if f.Name.Name == "main" {
			return nil
		}
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			file := fset.File(fd.Pos())
			sum := sha256.Sum256([]byte(tokens(src[file.Offset(fd.Type.Pos()):file.Offset(fd.End())])))
			out[Symbol(pkg, fd)] = blast.Fingerprint{Hash: hex.EncodeToString(sum[:]), Behavior: Behavior(fd)}
		}
		return nil
	})
	return out, err
}

// Symbol nombra una función como lo hace ssa.Function.String().
func Symbol(pkg string, fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return pkg + "." + fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	star := ""
	if s, ok := t.(*ast.StarExpr); ok {
		star, t = "*", s.X
	}
	name := typeName(t)
	return "(" + star + pkg + "." + name + ")." + fd.Name.Name
}

func typeName(t ast.Expr) string {
	switch x := t.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.IndexExpr:
		return typeName(x.X) + "[" + typeName(x.Index) + "]"
	case *ast.IndexListExpr:
		var ps []string
		for _, i := range x.Indices {
			ps = append(ps, typeName(i))
		}
		return typeName(x.X) + "[" + strings.Join(ps, ",") + "]"
	case *ast.ParenExpr:
		return typeName(x.X)
	}
	return "?"
}

// Behavior resume lo que hace una función, ignorando nombres locales y la forma del código: firma, llamadas (por
// nombre), literales, operadores y palabras de control, como multiconjunto ordenado.
func Behavior(fd *ast.FuncDecl) string {
	var parts []string
	var sig bytes.Buffer
	_ = printer.Fprint(&sig, token.NewFileSet(), fd.Type)
	parts = append(parts, "sig:"+sig.String())
	if fd.Body == nil {
		return strings.Join(parts, "|")
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			parts = append(parts, "call:"+callName(x.Fun))
		case *ast.BasicLit:
			parts = append(parts, "lit:"+x.Value)
		case *ast.BinaryExpr:
			parts = append(parts, "op:"+x.Op.String())
		case *ast.UnaryExpr:
			parts = append(parts, "op:u"+x.Op.String())
		case *ast.AssignStmt:
			if x.Tok != token.ASSIGN && x.Tok != token.DEFINE {
				parts = append(parts, "op:"+x.Tok.String())
			}
		case *ast.IncDecStmt:
			parts = append(parts, "op:"+x.Tok.String())
		case *ast.IfStmt:
			parts = append(parts, "ctl:if")
		case *ast.ForStmt, *ast.RangeStmt:
			parts = append(parts, "ctl:for")
		case *ast.SwitchStmt, *ast.TypeSwitchStmt:
			parts = append(parts, "ctl:switch")
		case *ast.ReturnStmt:
			parts = append(parts, "ctl:return")
		case *ast.BranchStmt:
			parts = append(parts, "ctl:"+x.Tok.String())
		case *ast.GoStmt:
			parts = append(parts, "ctl:go")
		case *ast.DeferStmt:
			parts = append(parts, "ctl:defer")
		case *ast.SelectorExpr:
			parts = append(parts, "sel:"+x.Sel.Name)
		}
		return true
	})
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func callName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return callName(x.X) + "." + x.Sel.Name
	case *ast.IndexExpr:
		return callName(x.X)
	case *ast.ParenExpr:
		return callName(x.X)
	}
	return "?"
}

// tokens devuelve los tokens de src separados por espacios, sin comentarios y sin los punto y coma implícitos
// antes de } o ), que dependen de si el bloque está en una línea o en varias.
func tokens(src []byte) string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile("", -1, len(src)), src, nil, 0)
	var out []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if (tok == token.RBRACE || tok == token.RPAREN) && len(out) > 0 && out[len(out)-1] == ";" {
			out = out[:len(out)-1]
		}
		switch {
		case tok == token.SEMICOLON:
			out = append(out, ";")
		case lit != "":
			out = append(out, lit)
		default:
			out = append(out, tok.String())
		}
	}
	if len(out) > 0 && out[len(out)-1] == ";" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, " ")
}

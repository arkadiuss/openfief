package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strings"
)

// branchingFrom is how many branches or loops a function has from which it is counted.
const branchingFrom = 3

// counts are the two numbers of a directory's Go code outside tests.
type counts struct {
	// Lines are the lines of its files, comments and blank ones included.
	Lines int
	// Branching are its functions that branch or loop branchingFrom times or more, error checks
	// aside.
	Branching int
}

// count reads every Go file of fsys that isn't a test's, whatever its build tags.
func count(fsys fs.FS) (counts, error) {
	var out counts
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		return countFile(&out, fsys, path)
	})
	if err != nil {
		return counts{}, fmt.Errorf("counting: %w", err)
	}
	return out, nil
}

// countFile adds the file of fsys at path to c.
func countFile(c *counts, fsys fs.FS, path string) error {
	src, err := fs.ReadFile(fsys, path)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	c.Lines += bytes.Count(src, []byte("\n"))
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && branches(fn) >= branchingFrom {
			c.Branching++
		}
	}
	return nil
}

// branches counts a function's ifs, loops, switches and selects, those of the functions written
// inside it too, each once however many cases it has. A check of an error alone is none.
func branches(fn *ast.FuncDecl) int {
	n := 0
	ast.Inspect(fn, func(node ast.Node) bool {
		switch s := node.(type) {
		case *ast.IfStmt:
			if !errorCheck(s.Cond) {
				n++
			}
		case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			n++
		}
		return true
	})
	return n
}

// errorCheck says whether a condition only asks whether there is an error: one compared with nil,
// or such comparisons negated or joined. Asking which error it is, with errors.Is or errors.As,
// decides something, and counts.
func errorCheck(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return errorCheck(e.X)
	case *ast.UnaryExpr:
		return e.Op == token.NOT && errorCheck(e.X)
	case *ast.BinaryExpr:
		return comparesError(e)
	}
	return false
}

// comparesError says whether e compares an error with nil, or joins two error checks.
func comparesError(e *ast.BinaryExpr) bool {
	if e.Op == token.LAND || e.Op == token.LOR {
		return errorCheck(e.X) && errorCheck(e.Y)
	}
	return (e.Op == token.EQL || e.Op == token.NEQ) && isNil(e.Y) && namesError(e.X)
}

// isNil says whether e is nil.
func isNil(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "nil"
}

// namesError says whether e is a variable or field named as an error is, such as err, askErr or
// failed.Err: only the syntax is read, so the name is all there is to go by.
func namesError(e ast.Expr) bool {
	var name string
	switch e := e.(type) {
	case *ast.Ident:
		name = e.Name
	case *ast.SelectorExpr:
		name = e.Sel.Name
	}
	return name == "err" || strings.HasSuffix(name, "Err")
}

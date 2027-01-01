//go:build !demohistory

package main

import (
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestAReleasedCorePlaysNoPast checks the core that is built without the tag demohistory, as every
// released one is: it has no command that plays a past, no part of it sets the clock of one, and
// what only the seed run needs, a passkey in software and the scripted agent, isn't in it.
func TestAReleasedCorePlaysNoPast(t *testing.T) {
	t.Parallel()
	if pastPlayer() != nil {
		t.Error("the core plays a past")
	}
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", ".").Output()
	noErr(t, "go list", err)
	for _, only := range []string{"/internal/identity/webauthn/virtual", "/plugins/agent-scripted/script"} {
		if slices.ContainsFunc(strings.Fields(string(out)), func(p string) bool { return strings.HasSuffix(p, only) }) {
			t.Errorf("the core has %s in it", only)
		}
	}
	files, err := filepath.Glob("*.go")
	noErr(t, "the core's files", err)
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
		noErr(t, name, err)
		if inReleasedCore(t, f) {
			setsNoPastClock(t, name, f)
		}
	}
}

// inReleasedCore says whether f is built without the tag demohistory.
func inReleasedCore(t *testing.T, f *ast.File) bool {
	t.Helper()
	for _, group := range f.Comments {
		for _, c := range group.List {
			if c.Pos() < f.Package && constraint.IsGoBuild(c.Text) {
				expr, err := constraint.Parse(c.Text)
				noErr(t, "a build constraint", err)
				return expr.Eval(func(tag string) bool { return tag != "demohistory" })
			}
		}
	}
	return true
}

// setsNoPastClock checks that f gives no part a clock of a past.
func setsNoPastClock(t *testing.T, name string, f *ast.File) {
	t.Helper()
	if n := pastClocks(f); n != 0 {
		t.Errorf("%s sets the clock of a past %d times", name, n)
	}
}

// pastClocks counts where f gives a part a clock of a past: a field played, and a store's WithClock.
// Either may hand on the clock that the part was given itself, d.played, which no released core sets.
// WithClock counts too where it isn't called at once, since what it gets then can't be told.
func pastClocks(f *ast.File) int {
	n, handed := 0, map[ast.Node]bool{}
	ast.Inspect(f, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.KeyValueExpr:
			if key, ok := node.Key.(*ast.Ident); ok && key.Name == "played" && !isSelector(node.Value, "played") {
				n++
			}
		case *ast.CallExpr:
			if isSelector(node.Fun, "WithClock") && len(node.Args) == 1 && isSelector(node.Args[0], "played") {
				handed[node.Fun] = true
			}
		case *ast.SelectorExpr:
			if isSelector(node, "WithClock") && !handed[node] {
				n++
			}
		}
		return true
	})
	return n
}

// isSelector says whether e is a selector of name, such as d.name.
func isSelector(e ast.Expr, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	return ok && s.Sel.Name == name
}

// TestPastClocksAreFound checks what counts as setting the clock of a past.
func TestPastClocksAreFound(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]int{
		"parts{played: d.played}":               0,
		"parts{played: d.now}":                  1,
		"parts{played: clock}":                  1,
		"store.New(db, pg.WithClock(d.played))": 0,
		"store.New(db, pg.WithClock(d.now))":    1,
		"store.New(db, pg.WithClock(time.Now))": 1,
		"options(pg.WithClock, d.played)":       1,
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "a.go", "package a\n\nvar x = "+code+"\n", 0)
		noErr(t, code, err)
		if got := pastClocks(f); got != want {
			t.Errorf("%s sets the clock of a past %d times, want %d", code, got, want)
		}
	}
}

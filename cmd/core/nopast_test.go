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

// setsNoPastClock checks that f gives no part a clock of a past. A part may hand on the one it was
// given itself, d.played.
func setsNoPastClock(t *testing.T, name string, f *ast.File) {
	t.Helper()
	ast.Inspect(f, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "played" {
			return true
		}
		if from, handed := kv.Value.(*ast.SelectorExpr); !handed || from.Sel.Name != "played" {
			t.Errorf("%s sets the clock of a past", name)
		}
		return true
	})
}

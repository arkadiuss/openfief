package archtest

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

// coreDir is the composition root (docs/dev/code-organization.md#the-composition-root).
const coreDir = "cmd/core"

// corePackages are the composition root's packages, those of its build tags included.
func corePackages(r *Repo) []*Package {
	var out []*Package
	for _, p := range r.Packages {
		if under(p.Path, coreDir) {
			out = append(out, p)
		}
	}
	return append(out, r.Tagged...)
}

// RootPorts checks that no type in cmd/core implements an interface that a context's app package
// declares: such a type answers a context's port in package main. The break names the type and
// every such interface it implements, so that one more is a line someone reviews. It sees neither
// a port that is a function nor a rule written as one.
func RootPorts(r *Repo) []Violation {
	ports := appInterfaces(r)
	var out []Violation
	for _, p := range corePackages(r) {
		reach := imported(p)
		for _, obj := range p.Info.Defs {
			name, ok := obj.(*types.TypeName)
			if !ok || name.IsAlias() || types.IsInterface(name.Type()) {
				continue
			}
			if met := implemented(name.Type(), ports, reach); len(met) > 0 {
				key := p.Path + " " + name.Name() + ": " + strings.Join(met, " ")
				out = append(out, Violation{RuleRootPorts, key, "a type in cmd/core implements a context's port: the code belongs to a context, or is a translator listed in the exceptions"})
			}
		}
	}
	return dedupe(out)
}

// appInterfaces are the interfaces of every context's app packages that ask for a method, by the
// name a break gives them, such as "fiefs/app.SleeveCash". A generic one is left out.
func appInterfaces(r *Repo) map[string]*types.TypeName {
	out := map[string]*types.TypeName{}
	for _, p := range r.Packages {
		if PlaceOf(p.Path).Layer != LayerApp {
			continue
		}
		for _, obj := range p.Info.Defs {
			if name, ok := obj.(*types.TypeName); ok && isPort(name) {
				out[strings.TrimPrefix(p.Path, treeInternal+"/")+"."+name.Name()] = name
			}
		}
	}
	return out
}

// isPort reports whether name is a package's own interface that asks for a method and takes no
// type parameter.
func isPort(name *types.TypeName) bool {
	if name.IsAlias() || name.Parent() != name.Pkg().Scope() {
		return false
	}
	named, ok := name.Type().(*types.Named)
	if !ok || named.TypeParams().Len() > 0 {
		return false
	}
	i, ok := named.Underlying().(*types.Interface)
	return ok && i.NumMethods() > 0 && i.IsMethodSet()
}

// imported are the packages p imports, directly or not, by their import path. A type of p can only
// be compared with an interface as p itself sees it: two loads of one package are two types.
func imported(p *Package) map[string]*types.Package {
	out := map[string]*types.Package{}
	var walk func(*types.Package)
	walk = func(t *types.Package) {
		for _, i := range t.Imports() {
			if out[i.Path()] == nil {
				out[i.Path()] = i
				walk(i)
			}
		}
	}
	walk(p.Types)
	return out
}

// implemented lists the ports that t or a pointer to it implements, in order.
func implemented(t types.Type, ports map[string]*types.TypeName, reach map[string]*types.Package) []string {
	var out []string
	for key, port := range ports {
		if seen := reach[port.Pkg().Path()]; seen != nil {
			if o, ok := seen.Scope().Lookup(port.Name()).(*types.TypeName); ok {
				port = o
			}
		}
		i, ok := port.Type().Underlying().(*types.Interface)
		if ok && (types.Implements(t, i) || types.Implements(types.NewPointer(t), i)) {
			out = append(out, key)
		}
	}
	slices.Sort(out)
	return out
}

// demoFiles are the files of cmd/core that make up a demo: its synthetic prices and market, the
// run that plays its past, and what waits for it. None runs on an owner's own data (D-68, D-300),
// so what they work out of money is no rule of the product's.
func demoFiles() []string {
	return []string{
		"demohistory.go", "demomarket.go", "demoprices.go", "pastplayer.go",
		"playedacts.go", "playedagent.go", "playedowner.go", "playedyear.go",
	}
}

// kernelAmounts are the kernel's money, quantity and decimal types.
func kernelAmounts() []string { return []string{"Money", "Quantity", "Decimal"} }

// amountReads are the methods of those that only read a value. Every other one computes or compares.
func amountReads() []string { return []string{"Amount", "Currency", "Decimal", "String"} }

// RootAmounts checks that nothing in cmd/core computes with or compares money, quantities or
// decimals, the demo's files aside: a sum or a comparison there is a rule that belongs to a context.
// The break names the function and what it calls or compares.
func RootAmounts(r *Repo) []Violation {
	var out []Violation
	for _, p := range corePackages(r) {
		for _, f := range p.Files {
			if p.Path == coreDir && slices.Contains(demoFiles(), filepath.Base(p.Fset.Position(f.Pos()).Filename)) {
				continue
			}
			for _, d := range f.Decls {
				out = append(out, amountsWorked(r, p, d)...)
			}
		}
	}
	return dedupe(out)
}

// amountsWorked returns what the declaration d computes with or compares.
func amountsWorked(r *Repo, p *Package, d ast.Decl) []Violation {
	var out []Violation
	add := func(what string) {
		key := p.Path + " " + declName(d) + " " + what
		out = append(out, Violation{RuleRootAmounts, key, "cmd/core computes with or compares an amount: that is a context's rule"})
	}
	ast.Inspect(d, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if of := computed(r, p, n); of != "" {
				add(of + "." + n.Sel.Name)
			}
		case *ast.BinaryExpr:
			if of := compared(r, p, n); of != "" {
				add(fmt.Sprintf("%s %s", of, n.Op))
			}
		}
		return true
	})
	return out
}

// computed names the amount type whose computing or comparing method n selects, "" for any other
// selector.
func computed(r *Repo, p *Package, n *ast.SelectorExpr) string {
	s, ok := p.Info.Selections[n]
	if !ok || s.Kind() == types.FieldVal || slices.Contains(amountReads(), n.Sel.Name) {
		return ""
	}
	method, ok := s.Obj().(*types.Func)
	if !ok {
		return ""
	}
	return amountType(r, method.Signature().Recv().Type())
}

// compared names the amount type of whose values n asks whether they are equal, "" for any other
// expression. Comparing two pointers asks nothing of an amount.
func compared(r *Repo, p *Package, n *ast.BinaryExpr) string {
	if n.Op != token.EQL && n.Op != token.NEQ {
		return ""
	}
	t := p.Info.TypeOf(n.X)
	if _, pointer := t.(*types.Pointer); pointer {
		return ""
	}
	return amountType(r, t)
}

// amountType names the kernel's amount type that t is, or points to, "" for any other.
func amountType(r *Repo, t types.Type) string {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || r.rel(named.Obj().Pkg().Path()) != "internal/kernel" {
		return ""
	}
	if !slices.Contains(kernelAmounts(), named.Obj().Name()) {
		return ""
	}
	return named.Obj().Name()
}

package archtest

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// approvalsPackage is where the approvals' consumers' side is.
const approvalsPackage = "internal/identity/app"

// FiefApprovalsTaken checks that no file that imports the fiefs or the execution context names
// Approvals.Use, called or passed on: it holds the approval before the change's own records,
// and every change of a fief holds the fief first. Such a kind has a taker, which uses the
// approval up last.
func FiefApprovalsTaken(r *Repo) []Violation {
	var out []Violation
	for _, p := range r.Packages {
		for _, f := range p.Files {
			if !slices.ContainsFunc(f.Imports, func(i *ast.ImportSpec) bool { return aboutFiefs(r, i) }) {
				continue
			}
			for _, d := range f.Decls {
				if namesUse(r, p.Info, d) {
					out = append(out, Violation{RuleFiefsTaken, p.Path + " " + declName(d), "an approval about a fief is used with Approvals.Use: have the kind's taker use it, last"})
				}
			}
		}
	}
	return dedupe(out)
}

// aboutFiefs says whether the import is of the fiefs or the execution context.
func aboutFiefs(r *Repo, i *ast.ImportSpec) bool {
	path, err := strconv.Unquote(i.Path.Value)
	path = strings.TrimPrefix(path, r.Module+"/")
	return err == nil && (under(path, "internal/fiefs") || under(path, "internal/execution"))
}

// namesUse says whether the declaration names the method Use of the approvals.
func namesUse(r *Repo, info *types.Info, d ast.Decl) bool {
	found := false
	ast.Inspect(d, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && !found {
			f, isFunc := info.Uses[id].(*types.Func)
			found = isFunc && f.Pkg() != nil && f.Pkg().Path() == r.Module+"/"+approvalsPackage && f.Name() == "Use"
		}
		return !found
	})
	return found
}

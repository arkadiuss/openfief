package archtest

import (
	"go/ast"
	"go/types"
	"slices"
)

// Where the public texts of errors and Connect's errors are made.
const (
	kernelPackage  = "internal/kernel"
	publicTextType = "PublicText"
	connectPackage = "connectrpc.com/connect"
)

// answersOwner lists where a Connect error's text can reach whoever made a
// call: the core, and the connectors that take the owner's own files and
// entries, whose reason the core shows.
func answersOwner() []string {
	return []string{treeInternal, "cmd", "plugins/ibkr-flex", "plugins/pl-treasury-bonds", "plugins/xtb"}
}

// PublicTexts checks what an error says to whoever made a call: every Connect
// error made where answersOwner lists is made of a kernel.PublicText, never of
// an error, whose text holds the chain of what wrapped it; no public text is
// built from an error's own; no reason is buried under its category's text
// (buriedReasons); and a sentinel's texts are constants, so that they name no
// value and LogSafe may name the sentinel.
func PublicTexts(r *Repo) []Violation {
	var out []Violation
	for _, p := range r.Packages {
		if !slices.ContainsFunc(answersOwner(), func(dir string) bool { return under(p.Path, dir) }) {
			continue
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				for key, detail := range publicTextBreaks(r, p.Info, d) {
					out = append(out, Violation{RulePublicTexts, p.Path + " " + declName(d) + " " + key, detail})
				}
			}
		}
	}
	return dedupe(append(out, buriedReasons(r)...))
}

// publicTextBreaks lists what is wrong in one declaration, the detail by key.
func publicTextBreaks(r *Repo, info *types.Info, d ast.Decl) map[string]string {
	out := map[string]string{}
	called := map[*ast.Ident]bool{}
	ast.Inspect(d, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			called[calledIdent(n)] = true
			switch {
			case sendsError(r, info, n):
				out["sends an error"] = "a Connect error is made of a kernel.PublicText, such as kernel.PublicTextOf(err), never of an error"
			case quotesError(r, info, n):
				out["quotes an error"] = "a public text is written for whoever made the call, never taken from an error's own text"
			}
		case *ast.CompositeLit:
			if variesSentinel(r, info, n) {
				out["has a sentinel that varies"] = "a sentinel's texts are constants: a text that names a value goes with kernel.Refuse"
			}
		case *ast.Ident:
			if !called[n] && isNewConnectError(info.Uses[n]) {
				out["passes NewError on"] = "connect.NewError is called where it is named, so that its text can be checked"
			}
		}
		return true
	})
	return out
}

// sendsError says whether a call makes a Connect error of anything but a
// public text.
func sendsError(r *Repo, info *types.Info, call *ast.CallExpr) bool {
	f := callee(info, call)
	return f != nil && isNewConnectError(f) && (len(call.Args) != 2 || !isKernel(r, info.TypeOf(call.Args[1]), publicTextType))
}

// variesSentinel says whether a literal is a sentinel with a text that is no
// constant.
func variesSentinel(r *Repo, info *types.Info, lit *ast.CompositeLit) bool {
	if !isKernel(r, info.TypeOf(lit), "RefusalError") {
		return false
	}
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			e = kv.Value
		}
		if info.Types[e].Value == nil {
			return true
		}
	}
	return false
}

// calledIdent is the identifier a call names its function by, or nil.
func calledIdent(call *ast.CallExpr) *ast.Ident {
	switch fn := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return fn
	case *ast.SelectorExpr:
		return fn.Sel
	}
	return nil
}

// isNewConnectError says whether o is connect.NewError.
func isNewConnectError(o types.Object) bool {
	f, ok := o.(*types.Func)
	return ok && f.Pkg() != nil && f.Pkg().Path() == connectPackage && f.Name() == "NewError"
}

// isKernel says whether t is the kernel's type of that name.
func isKernel(r *Repo, t types.Type, name string) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Name() == name && r.rel(named.Obj().Pkg().Path()) == kernelPackage
}

// quotesError says whether a call converts an error's own text to a public
// text.
func quotesError(r *Repo, info *types.Info, conv *ast.CallExpr) bool {
	if !info.Types[conv.Fun].IsType() || !isKernel(r, info.TypeOf(conv.Fun), publicTextType) {
		return false
	}
	found := false
	for _, e := range conv.Args {
		ast.Inspect(e, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && textOfError(info, call) {
				found = true
			}
			return !found
		})
	}
	return found
}

// textOfError says whether a call gives an error's own text: Error(), or a
// formatter that takes an error.
func textOfError(info *types.Info, call *ast.CallExpr) bool {
	f := callee(info, call)
	if f == nil {
		return false
	}
	if f.Name() == errorMethod && len(call.Args) == 0 {
		return true
	}
	return isFormatter(f) && slices.ContainsFunc(call.Args, func(a ast.Expr) bool {
		t := info.TypeOf(a)
		return t != nil && isError(t)
	})
}

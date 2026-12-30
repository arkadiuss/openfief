package archtest

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
)

// refuseFunc names kernel.Refuse, which gives a case a text of its own.
const refuseFunc = "Refuse"

// buriedReasons checks that a refusal's reason reaches whoever made the call.
// Where an error is wrapped after a sentinel with a public text ("%w: %w"),
// kernel.PublicTextOf reads the sentinel's text unless the reason has one of
// its own. So a plain errors.New sentinel must not be the reason, written there
// or returned by the function whose error is wrapped: the owner would read the
// general text of the category, about something else.
//
// internal/identity is left out: its service sends only the text of an error's
// class, so that a reason tells nothing to someone who may not know it. The
// rule doesn't see through an interface's method or a value that isn't an
// error returned by a function, such as a parameter, a callback's error or one
// in errors.Join. Nor does it see a reason that stands only in the format string
// ("%w: no sleeve"), or an error type without a public text: give those cases
// one with kernel.Refuse.
func buriedReasons(r *Repo) []Violation {
	s := findSentinels(r)
	var out []Violation
	eachFunc(r, func(p *Package, fn *ast.FuncDecl) {
		if !under(p.Path, treeInternal) || under(p.Path, "internal/identity") {
			return
		}
		for _, reason := range s.buriedIn(p.Info, fn) {
			out = append(out, Violation{RulePublicTexts, p.Path + " " + declName(fn) + " buries " + reason, "a reason wrapped after a sentinel with a public text needs one of its own (kernel.RefusalError), or the case one with kernel.Refuse"})
		}
	})
	return dedupe(out)
}

// eachDecl calls do for every declaration of r's packages.
func eachDecl(r *Repo, do func(p *Package, d ast.Decl)) {
	for _, p := range r.Packages {
		for _, f := range p.Files {
			for _, d := range f.Decls {
				do(p, d)
			}
		}
	}
}

// eachFunc calls do for every function of r's packages that has a body.
func eachFunc(r *Repo, do func(p *Package, fn *ast.FuncDecl)) {
	eachDecl(r, func(p *Package, d ast.Decl) {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			do(p, fn)
		}
	})
}

// sentinels are the repository's error variables, and which plain ones each
// function returns.
type sentinels struct {
	public   map[types.Object]bool
	plain    map[types.Object]string
	returned map[types.Object]map[string]bool
}

// findSentinels reads r's package-level errors, those with a public text and
// those made with errors.New, and follows the plain ones through the functions
// that return them or what another function returned.
func findSentinels(r *Repo) *sentinels {
	s := &sentinels{public: map[types.Object]bool{}, plain: map[types.Object]string{}, returned: map[types.Object]map[string]bool{}}
	eachDecl(r, func(p *Package, d ast.Decl) {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
			s.declared(r, p, g)
		}
	})
	calls := map[types.Object][]types.Object{}
	eachFunc(r, func(p *Package, fn *ast.FuncDecl) {
		o := p.Info.Defs[fn.Name]
		s.returned[o], calls[o] = s.returnedBy(p.Info, fn)
	})
	for changed := true; changed; {
		changed = false
		for o, from := range calls {
			before := len(s.returned[o])
			for _, c := range from {
				maps.Copy(s.returned[o], s.returned[c])
			}
			changed = changed || len(s.returned[o]) > before
		}
	}
	return s
}

// declared adds the sentinels g declares in p.
func (s *sentinels) declared(r *Repo, p *Package, g *ast.GenDecl) {
	for _, spec := range g.Specs {
		v, ok := spec.(*ast.ValueSpec)
		if !ok || len(v.Values) != len(v.Names) {
			continue
		}
		for i, value := range v.Values {
			o := p.Info.Defs[v.Names[i]]
			if isRefusal(r, p.Info, value) {
				s.public[o] = true
			} else if isErrorsNew(p.Info, value) {
				s.plain[o] = p.Path + "." + v.Names[i].Name
			}
		}
	}
}

// isRefusal says whether e is the address of a kernel.RefusalError literal.
func isRefusal(r *Repo, info *types.Info, e ast.Expr) bool {
	addr, ok := e.(*ast.UnaryExpr)
	if !ok {
		return false
	}
	lit, ok := addr.X.(*ast.CompositeLit)
	return ok && isKernel(r, info.TypeOf(lit), "RefusalError")
}

// isErrorsNew says whether e is a call of errors.New.
func isErrorsNew(info *types.Info, e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	f := callee(info, call)
	return f != nil && f.Pkg() != nil && f.Pkg().Path() == "errors" && f.Name() == "New"
}

// returnedBy lists the plain sentinels fn's return statements name, and the
// functions whose errors it returns.
func (s *sentinels) returnedBy(info *types.Info, fn *ast.FuncDecl) (map[string]bool, []types.Object) {
	named := map[string]bool{}
	var from []types.Object
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for _, e := range ret.Results {
			for _, o := range s.reasons(info, fn, e) {
				if name := s.plain[o]; name != "" {
					named[name] = true
				} else {
					from = append(from, o)
				}
			}
		}
		return true
	})
	return named, from
}

// reasons lists what an error expression stands for: the plain sentinels it
// names and the functions its errors came from. A case given a text of its own
// with kernel.Refuse stands for nothing plain, and neither does one whose
// sentinel has a public text: buriedReasons names it where it is made.
func (s *sentinels) reasons(info *types.Info, fn *ast.FuncDecl, e ast.Expr) []types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		if isErrorf(info, e) {
			return s.wrappedReasons(info, fn, e)
		}
		if f := callee(info, e); f != nil && f.Name() != refuseFunc {
			return []types.Object{f}
		}
	case *ast.Ident:
		o := info.Uses[e]
		if s.plain[o] != "" {
			return []types.Object{o}
		}
		return assignedFrom(info, fn, o, e.Pos())
	case *ast.SelectorExpr:
		if o := info.Uses[e.Sel]; s.plain[o] != "" {
			return []types.Object{o}
		}
	}
	return nil
}

// wrappedReasons lists the reasons of the errors a fmt.Errorf call wraps.
func (s *sentinels) wrappedReasons(info *types.Info, fn *ast.FuncDecl, call *ast.CallExpr) []types.Object {
	var out []types.Object
	for _, a := range errorArgs(info, call) {
		if s.hasText(info, a) {
			return nil
		}
		out = append(out, s.reasons(info, fn, a)...)
	}
	return out
}

// errorArgs lists the errors a fmt.Errorf call formats.
func errorArgs(info *types.Info, call *ast.CallExpr) []ast.Expr {
	return slices.DeleteFunc(slices.Clone(call.Args[1:]), func(a ast.Expr) bool {
		t := info.TypeOf(a)
		return t == nil || !isError(t)
	})
}

// hasText says whether e is a sentinel with a public text, or a case Refuse
// gave one.
func (s *sentinels) hasText(info *types.Info, e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return s.public[info.Uses[e]]
	case *ast.SelectorExpr:
		return s.public[info.Uses[e.Sel]]
	case *ast.CallExpr:
		return isRefuse(info, e)
	}
	return false
}

// isRefuse says whether e is a call of kernel.Refuse.
func isRefuse(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	f := callee(info, call)
	return f != nil && f.Name() == refuseFunc
}

// buriedIn names the plain sentinels fn wraps after one with a public text.
func (s *sentinels) buriedIn(info *types.Info, fn *ast.FuncDecl) []string {
	out := map[string]bool{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && isErrorf(info, call) {
			for _, o := range s.behindText(info, fn, call) {
				if name := s.plain[o]; name != "" {
					out[name] = true
				}
				maps.Copy(out, s.returned[o])
			}
		}
		return true
	})
	return slices.Sorted(maps.Keys(out))
}

// behindText lists the reasons a fmt.Errorf call wraps after a sentinel with a
// public text: none when the case has a text of its own.
func (s *sentinels) behindText(info *types.Info, fn *ast.FuncDecl, call *ast.CallExpr) []types.Object {
	args := errorArgs(info, call)
	first := slices.IndexFunc(args, func(a ast.Expr) bool { return s.hasText(info, a) })
	if first < 0 || slices.ContainsFunc(args, func(a ast.Expr) bool { return isRefuse(info, a) }) {
		return nil
	}
	var out []types.Object
	for _, a := range args[first+1:] {
		if !s.hasText(info, a) {
			out = append(out, s.reasons(info, fn, a)...)
		}
	}
	return out
}

// assignedFrom lists the function the error o was last assigned from before
// pos in fn.
func assignedFrom(info *types.Info, fn *ast.FuncDecl, o types.Object, pos token.Pos) []types.Object {
	var last []types.Object
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Pos() >= pos || !assigns(info, a, o) {
			return true
		}
		if call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); ok && !isErrorf(info, call) {
			if f := callee(info, call); f != nil {
				last = []types.Object{f}
			}
		}
		return true
	})
	return last
}

// assigns says whether a gives o the value of one call.
func assigns(info *types.Info, a *ast.AssignStmt, o types.Object) bool {
	return len(a.Rhs) == 1 && slices.ContainsFunc(a.Lhs, func(l ast.Expr) bool {
		id, ok := l.(*ast.Ident)
		return ok && (info.Defs[id] == o || info.Uses[id] == o)
	})
}

// isErrorf says whether call is fmt.Errorf with something to format.
func isErrorf(info *types.Info, call *ast.CallExpr) bool {
	f := callee(info, call)
	return f != nil && f.Pkg() != nil && f.Pkg().Path() == "fmt" && f.Name() == "Errorf" && len(call.Args) > 1
}

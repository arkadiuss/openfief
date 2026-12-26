package archtest

import (
	"go/ast"
	"go/types"
)

// The agents' budget ledger and order gateway, and the one place that makes them.
const (
	budgetLedger = "BudgetLedger"
	orderGateway = "Gateway"
	executionApp = "internal/execution/app"
	tradingMaker = "cmd/core newTrading"
)

// Trading checks that only cmd/core's newTrading makes a budget ledger or an order
// gateway: another one could be without the audit log, the fiefs' own rules or the
// comparison with the broker (D-248, D-250), and nothing at run time would show it.
func Trading(r *Repo) []Violation {
	var out []Violation
	for _, p := range r.Packages {
		if under(p.Path, executionApp) {
			continue
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				if where := p.Path + " " + declName(d); where != tradingMaker {
					out = append(out, tradingMade(r, p, d, where)...)
				}
			}
		}
	}
	return dedupe(out)
}

// tradingMade returns what the declaration where makes of the two.
func tradingMade(r *Repo, p *Package, d ast.Decl, where string) []Violation {
	var out []Violation
	ast.Inspect(d, func(n ast.Node) bool {
		if made := tradingPart(r, p.Info, n); made != "" {
			out = append(out, Violation{RuleTrading, where + " makes a " + made, "only newTrading in cmd/core/trading.go makes one, with everything it has to ask"})
		}
		return true
	})
	return out
}

// tradingPart returns which of the two n makes, by the name of its constructor or by a
// literal of its type, "" for neither.
func tradingPart(r *Repo, info *types.Info, n ast.Node) string {
	switch n := n.(type) {
	case *ast.Ident:
		fn, ok := info.Uses[n].(*types.Func)
		if !ok || !inExecutionApp(r, fn) || fn.Signature().Recv() != nil {
			return ""
		}
		return map[string]string{"New": budgetLedger, "NewGateway": orderGateway}[fn.Name()]
	case *ast.CompositeLit:
		t, ok := types.Unalias(info.TypeOf(n)).(*types.Named)
		if ok && inExecutionApp(r, t.Obj()) && (t.Obj().Name() == budgetLedger || t.Obj().Name() == orderGateway) {
			return t.Obj().Name()
		}
	}
	return ""
}

// inExecutionApp says whether o is declared in the execution context's use cases.
func inExecutionApp(r *Repo, o types.Object) bool {
	return o.Pkg() != nil && r.rel(o.Pkg().Path()) == executionApp
}

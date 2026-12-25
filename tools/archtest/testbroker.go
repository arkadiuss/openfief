package archtest

// testBroker is the broker whose fills and faults a test scripts.
const testBroker = "internal/execution/brokertest"

// TestBroker checks that only tests import the broker made for them: no program may
// trade at a broker that forgets everything when it stops and does what a test tells
// it to. The product's own simulated broker is internal/execution/app/simbroker
// (D-233).
func TestBroker(r *Repo) []Violation {
	var out []Violation
	for _, p := range r.Packages {
		for _, imp := range p.Imports {
			if under(imp, testBroker) && !under(p.Path, testBroker) {
				out = append(out, Violation{RuleTestBroker, edge(p.Path, imp), "only _test.go files import the tests' broker; the product's is internal/execution/app/simbroker"})
			}
		}
	}
	return out
}

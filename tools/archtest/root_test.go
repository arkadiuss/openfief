package archtest_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/tools/archtest"
)

// portsFixture is a context with one port over a type of its own domain, and an interface that is
// no port because it isn't in an app package.
const portsFixture = `
-- internal/fiefs/f.go --
package fiefs
type ID string
type Reader interface{ Read(ID) error }
-- internal/fiefs/app/a.go --
package app
import "example.com/fix/internal/fiefs"
type Cash interface{ Spare(fiefs.ID) error }
type Anything interface{}
`

// amountsFixture is a kernel with an amount that can be summed, compared and read.
const amountsFixture = `
-- internal/kernel/k.go --
package kernel
type Money struct{ amount int }
func (m Money) Add(o Money) Money { return m }
func (m Money) Cmp(o Money) int { return 0 }
func (m Money) Amount() int { return m.amount }
func (m Money) String() string { return "" }
func NewMoney() Money { return Money{} }
`

// TestRootLists checks the lists of the composition root's rules against code where one listed
// break still happens and another no longer does: the second alone is stale, and fails.
func TestRootLists(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		rule        func(*archtest.Repo) []archtest.Violation
		archive     string
		still, gone archtest.Entry
	}{
		"ports": {
			archtest.RootPorts, portsFixture + `
-- cmd/core/main.go --
package main
import (
	"example.com/fix/internal/fiefs"
	_ "example.com/fix/internal/fiefs/app"
)
type cash struct{}
func (cash) Spare(fiefs.ID) error { return nil }
func main() {}
`,
			archtest.Entry{Rule: archtest.RuleRootPorts, Key: "cmd/core cash: fiefs/app.Cash", Reason: "a break of today"},
			archtest.Entry{Rule: archtest.RuleRootPorts, Key: "cmd/core answer: fiefs/app.Cash", Reason: "moved since"},
		},
		"amounts": {
			archtest.RootAmounts, amountsFixture + `
-- cmd/core/main.go --
package main
import "example.com/fix/internal/kernel"
func twice(a kernel.Money) kernel.Money { return a.Add(a) }
func main() {}
`,
			archtest.Entry{Rule: archtest.RuleRootAmounts, Key: "cmd/core twice Money.Add", Reason: "a break of today"},
			archtest.Entry{Rule: archtest.RuleRootAmounts, Key: "cmd/core sum Money.Add", Reason: "moved since"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fresh, stale := archtest.Compare(tt.rule(loadFixture(t, tt.archive)), []archtest.Entry{tt.still, tt.gone})
			if diff := cmp.Diff([]archtest.Entry{tt.gone}, stale); diff != "" {
				t.Errorf("stale (-want +got):\n%s", diff)
			}
			if len(fresh) != 0 {
				t.Errorf("fresh: %v", fresh)
			}
		})
	}
}

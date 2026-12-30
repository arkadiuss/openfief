package ghostfolio

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/portfolio"
)

// Actual is what Ghostfolio holds now, as far as the view looks.
type Actual struct {
	// Accounts are the IDs of every account the Ghostfolio user has.
	Accounts []string
	// Leftover are the IDs of those the view created for an account the
	// record no longer has (Leftovers); they are to hold nothing.
	Leftover []string
	// Activities are the activities in owned accounts. Any other is left
	// out of the plan.
	Activities []Activity
	// Balances are the cash balances of owned accounts. Any other is left
	// out of the plan.
	Balances []Balance
}

// Plan is what one sync changes in Ghostfolio, in the order Syncer applies
// it (D-64, D-108): create the missing owned accounts, delete the stale
// activities an import would otherwise skip or move to another asset,
// import the missing activities with every asset's full price history,
// delete the remaining stale activities, one by one or a whole owned
// account at a time, then set the cash balances that differ and delete the
// ones that shouldn't be there.
type Plan struct {
	CreateAccounts []Account
	// PreDelete are the stale activities an import would trip over, the one
	// exception to importing first (D-64): one that a missing activity
	// duplicates in every field Ghostfolio's import compares, such as one
	// moved to another owned account. Ghostfolio would skip that import;
	// the import then brings back any asset the delete removed, with its
	// prices. An activity on a MANUAL asset an earlier version left is
	// deleted after the import like any stale one: bond assets have names
	// no earlier version used (BondName), so the import never reuses it.
	PreDelete []Activity
	Import    []Activity
	// Assets are always sent, so every sync sends the full price history.
	Assets []AssetProfile
	Delete []Activity
	// Clear are owned accounts that should hold no activity but do: each is
	// emptied with one bulk delete filtered to it.
	Clear []string
	// SetBalances are the desired cash balances Ghostfolio lacks or holds
	// with another value; Ghostfolio keeps one per account and date.
	SetBalances []Balance
	// DeleteBalances are the owned accounts' balances on dates that should
	// have none.
	DeleteBalances []Balance
}

// IsEmpty reports whether p changes nothing but the price history.
func (p *Plan) IsEmpty() bool {
	return len(p.CreateAccounts) == 0 && len(p.PreDelete) == 0 && len(p.Import) == 0 &&
		len(p.Delete) == 0 && len(p.Clear) == 0 && len(p.SetBalances) == 0 && len(p.DeleteBalances) == 0
}

// MakePlan compares desired with actual and returns what to change (D-4,
// D-64). Only accounts in desired, and those left over from an account the
// record no longer has, are owned: an activity anywhere else is never
// touched. An activity is kept when one in actual agrees with it in
// every field, comment included; a desired activity nothing agrees with is
// imported, and an activity in an owned account that matches no desired
// one is stale and deleted. So a manual edit is reverted: the edited
// activity is stale and the desired one is imported again. Cash balances
// are compared by account and date the same way.
func MakePlan(desired *Desired, actual *Actual) Plan {
	owned := map[string]bool{}
	for _, a := range desired.Accounts {
		owned[a.ID] = true
	}
	for _, id := range actual.Leftover {
		owned[id] = true
	}
	p := Plan{Assets: desired.Assets}
	for _, a := range desired.Accounts {
		if !slices.Contains(actual.Accounts, a.ID) {
			p.CreateAccounts = append(p.CreateAccounts, a)
		}
	}
	var acts []Activity
	for i := range actual.Activities {
		if owned[actual.Activities[i].AccountID] {
			acts = append(acts, actual.Activities[i])
		}
	}
	slices.SortFunc(acts, func(a, b Activity) int { return cmp.Compare(a.ID, b.ID) })
	kept := make([]bool, len(acts))
	wanted := map[string]bool{}
	for i := range desired.Activities {
		d := &desired.Activities[i]
		wanted[d.AccountID] = true
		if !keep(acts, kept, d) {
			p.Import = append(p.Import, *d)
		}
	}
	p.splitStale(acts, kept, wanted)
	p.balances(desired.Balances, actual.Balances, owned)
	return p
}

// maxLeftoverRounds is how many accounts of one name, each created after the
// one before it was removed, Leftovers looks for.
const maxLeftoverRounds = 20

// Leftovers returns the IDs of those of existing that the view instance named
// instance created for an account that is no longer in the record, such as
// one the owner deleted (D-120): desired doesn't have it, and its ID is the
// one the view derives for the account of its name (portfolio.KeyFromName,
// ledger.NewAccountID), alone or for its cash in the account's currency. No
// account of the owner's own has such an ID. One whose name was changed, in
// OpenFief before the view created it or in Ghostfolio after, is not found.
//
// None is left over while the record lists no account at all: that is also what
// the view sees once every grant it held has ended, such as after it was
// installed again, and then nothing may be emptied. So the last account's
// deletion isn't cleaned up.
func Leftovers(instance string, existing []Account, desired *Desired) []string {
	if len(desired.Accounts) == 0 {
		return nil
	}
	var out []string
	for i := range existing {
		e := &existing[i]
		wanted := slices.ContainsFunc(desired.Accounts, func(d Account) bool { return d.ID == e.ID })
		if !wanted && derived(instance, e) {
			out = append(out, e.ID)
		}
	}
	return out
}

// derived reports whether the view instance named instance derives a's ID for
// the account a's name makes the ID of.
func derived(instance string, a *Account) bool {
	name, cash := strings.CutSuffix(a.Name, " ("+a.Currency.String()+")")
	key, err := portfolio.KeyFromName(name)
	if err != nil {
		return false
	}
	var rounds []ledger.AccountID
	for range maxLeftoverRounds {
		id := ledger.NewAccountID(ledger.AccountID(key), rounds)
		if a.ID == AccountUUID(instance, id) || cash && a.ID == CashAccountUUID(instance, id, a.Currency) {
			return true
		}
		rounds = append(rounds, id)
	}
	return false
}

// balances plans the cash balances: a desired balance no actual one agrees
// with is set, and an owned account's balance on a date with no desired
// one is deleted. Setting a balance replaces the one of its date.
func (p *Plan) balances(desired, actual []Balance, owned map[string]bool) {
	want := map[string]map[kernel.Date]bool{}
	for i := range desired {
		d := &desired[i]
		if want[d.AccountID] == nil {
			want[d.AccountID] = map[kernel.Date]bool{}
		}
		want[d.AccountID][d.Date] = true
		if !slices.ContainsFunc(actual, func(a Balance) bool { return a.sameAs(d) }) {
			p.SetBalances = append(p.SetBalances, *d)
		}
	}
	for _, a := range actual {
		if owned[a.AccountID] && !want[a.AccountID][a.Date] {
			p.DeleteBalances = append(p.DeleteBalances, a)
		}
	}
	slices.SortFunc(p.DeleteBalances, func(a, b Balance) int { return cmp.Compare(a.ID, b.ID) })
}

// keep marks the first activity in acts not yet kept that agrees with d in
// every field, and reports whether there was one.
func keep(acts []Activity, kept []bool, d *Activity) bool {
	for j := range acts {
		if !kept[j] && acts[j].sameAs(d) {
			kept[j] = true
			return true
		}
	}
	return false
}

// blocksImport reports whether the stale activity s must go before p's
// imports (Plan.PreDelete): an import duplicates it.
func (p *Plan) blocksImport(s *Activity) bool {
	return slices.ContainsFunc(p.Import, func(d Activity) bool { return d.duplicateOf(s) })
}

// splitStale sorts the stale activities, those in acts not kept, into
// PreDelete, Clear and Delete. wanted holds the owned accounts with a
// desired activity.
func (p *Plan) splitStale(acts []Activity, kept []bool, wanted map[string]bool) {
	blocked := map[string]bool{}
	var stale []Activity
	for i := range acts {
		if kept[i] {
			continue
		}
		s := acts[i]
		if p.blocksImport(&s) {
			p.PreDelete = append(p.PreDelete, s)
			blocked[s.AccountID] = true
			continue
		}
		stale = append(stale, s)
	}
	emptied := map[string]bool{}
	for i := range stale {
		if id := stale[i].AccountID; !wanted[id] && !blocked[id] {
			emptied[id] = true
		}
	}
	p.Clear = slices.Sorted(maps.Keys(emptied))
	for i := range stale {
		if !emptied[stale[i].AccountID] {
			p.Delete = append(p.Delete, stale[i])
		}
	}
}

// ErrPreviewMismatch reports an import whose dry run differs from what the
// view sent: Ghostfolio would skip an activity as a duplicate, or store it
// under another account or symbol, as it does when the owner's own asset
// has the name of the view's asset.
var ErrPreviewMismatch = errors.New("the dry run of a Ghostfolio import differs from it")

// ImportedActivity is one activity of an import's response: the activity as
// Ghostfolio would store it, and whether it would skip it as a duplicate.
type ImportedActivity struct {
	Activity  Activity
	Duplicate bool
}

// CheckPreview returns nil when the dry run preview of an import of sent
// shows every activity stored as sent: one previewed activity per comment,
// none a duplicate, each in the same account under the same data source
// and symbol. Otherwise it returns an error wrapping ErrPreviewMismatch
// that names the first comment that differs.
func CheckPreview(sent []Activity, preview []ImportedActivity) error {
	if len(sent) != len(preview) {
		return fmt.Errorf("%w: %d activities sent, %d previewed", ErrPreviewMismatch, len(sent), len(preview))
	}
	byComment := map[string]*ImportedActivity{}
	for i := range preview {
		byComment[preview[i].Activity.Comment] = &preview[i]
	}
	for i := range sent {
		s := &sent[i]
		pa, ok := byComment[s.Comment]
		switch {
		case !ok:
			return fmt.Errorf("%w: %q is not in the preview", ErrPreviewMismatch, s.Comment)
		case pa.Duplicate:
			return fmt.Errorf("%w: %q would be skipped as a duplicate", ErrPreviewMismatch, s.Comment)
		case pa.Activity.AccountID != s.AccountID || pa.Activity.DataSource != s.DataSource || pa.Activity.Symbol != s.Symbol:
			return fmt.Errorf("%w: %q would be stored under another account or symbol", ErrPreviewMismatch, s.Comment)
		}
	}
	return nil
}

// Batch is one import: activities and the assets they need.
type Batch struct {
	Activities []Activity
	Assets     []AssetProfile
}

// Batches splits an import of acts with assets into imports of at most size
// activities each. Each batch carries the assets its activities use, since
// Ghostfolio creates a new asset only with an activity that uses it; the
// first batch also carries every asset no activity uses, so their prices
// are sent too. With no activities there is one batch of assets alone.
func Batches(acts []Activity, assets []AssetProfile, size int) []Batch {
	used := map[string]bool{}
	var out []Batch
	for start := 0; start < len(acts) || start == 0; start += size {
		end := min(start+size, len(acts))
		b := Batch{Activities: acts[start:end]}
		syms := map[string]bool{}
		for i := range b.Activities {
			syms[b.Activities[i].Symbol] = true
		}
		for _, as := range assets {
			if syms[as.Symbol] {
				b.Assets = append(b.Assets, as)
				used[as.Symbol] = true
			}
		}
		out = append(out, b)
		if end == len(acts) {
			break
		}
	}
	for _, as := range assets {
		if !used[as.Symbol] {
			out[0].Assets = append(out[0].Assets, as)
		}
	}
	return out
}

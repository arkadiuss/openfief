package ghostfolio_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/ghostfolio"
)

// fakeGhostfolio is Ghostfolio as ghostfolioModel models it, behind the
// Ghostfolio port. It logs every call, can turn the restricted view on or
// answer every dry run with duplicates, and names version as its version,
// a supported one when empty.
type fakeGhostfolio struct {
	ghostfolioModel

	restricted    bool
	duplicateDrys bool
	version       string
	calls         []string
	// created are the accounts the view created, with their names.
	created []ghostfolio.Account
}

func (f *fakeGhostfolio) Login(context.Context) error {
	f.calls = append(f.calls, "login")
	return nil
}

func (f *fakeGhostfolio) Version(context.Context) (string, error) {
	f.calls = append(f.calls, "version")
	if f.version == "" {
		return "3.93.0", nil
	}
	return f.version, nil
}

func (f *fakeGhostfolio) User(context.Context) (ghostfolio.User, error) {
	f.calls = append(f.calls, "user")
	c, err := kernel.ParseCurrency("PLN")
	if err != nil {
		return ghostfolio.User{}, fmt.Errorf("base currency: %w", err)
	}
	return ghostfolio.User{ID: gfUser, BaseCurrency: c, RestrictedView: f.restricted}, nil
}

func (f *fakeGhostfolio) Accounts(context.Context) ([]ghostfolio.Account, error) {
	f.calls = append(f.calls, "accounts")
	out := make([]ghostfolio.Account, 0, len(f.accounts))
	for _, id := range f.accounts {
		a := ghostfolio.Account{ID: id, Name: "My account"}
		if i := slices.IndexFunc(f.created, func(c ghostfolio.Account) bool { return c.ID == id }); i >= 0 {
			a = f.created[i]
		}
		out = append(out, a)
	}
	return out, nil
}

func (f *fakeGhostfolio) CreateAccount(_ context.Context, a ghostfolio.Account) error {
	f.calls = append(f.calls, "create account")
	f.accounts = append(f.accounts, a.ID)
	f.created = append(f.created, a)
	return nil
}

func (f *fakeGhostfolio) Activities(_ context.Context, accounts []string) ([]ghostfolio.Activity, error) {
	f.calls = append(f.calls, "activities")
	var out []ghostfolio.Activity
	for i := range f.activities {
		if slices.Contains(accounts, f.activities[i].AccountID) {
			out = append(out, f.activities[i])
		}
	}
	return out, nil
}

func (f *fakeGhostfolio) Import(_ context.Context, b *ghostfolio.Batch, dryRun bool) ([]ghostfolio.ImportedActivity, error) {
	var out []ghostfolio.ImportedActivity
	if dryRun {
		f.calls = append(f.calls, fmt.Sprintf("dry run %d", len(b.Activities)))
		for i := range b.Activities {
			out = append(out, ghostfolio.ImportedActivity{Activity: b.Activities[i], Duplicate: f.duplicateDrys})
		}
		return out, nil
	}
	f.calls = append(f.calls, fmt.Sprintf("import %d", len(b.Activities)))
	for i := range b.Activities {
		a := b.Activities[i]
		if slices.ContainsFunc(f.activities, func(x ghostfolio.Activity) bool { return duplicate(&a, &x) }) {
			continue
		}
		f.next++
		a.ID = fmt.Sprintf("g-%03d", f.next)
		f.activities = append(f.activities, a)
		out = append(out, ghostfolio.ImportedActivity{Activity: a})
	}
	return out, nil
}

func (f *fakeGhostfolio) DeleteActivity(_ context.Context, id string) error {
	f.calls = append(f.calls, "delete")
	f.activities = slices.DeleteFunc(f.activities, func(a ghostfolio.Activity) bool { return a.ID == id })
	return nil
}

func (f *fakeGhostfolio) DeleteActivitiesInAccounts(_ context.Context, accounts []string) error {
	if len(accounts) == 0 {
		return ghostfolio.ErrNoAccountFilter
	}
	f.calls = append(f.calls, "bulk delete")
	f.activities = slices.DeleteFunc(f.activities, func(a ghostfolio.Activity) bool { return slices.Contains(accounts, a.AccountID) })
	return nil
}

func (f *fakeGhostfolio) Balances(_ context.Context, account string) ([]ghostfolio.Balance, error) {
	f.calls = append(f.calls, "read balances")
	return f.balancesIn(func(id string) bool { return id == account }), nil
}

func (f *fakeGhostfolio) SetBalance(_ context.Context, b *ghostfolio.Balance) error {
	f.calls = append(f.calls, "set balance")
	f.balances = slices.DeleteFunc(f.balances, func(o ghostfolio.Balance) bool { return o.AccountID == b.AccountID && o.Date == b.Date })
	f.addBalance(*b)
	return nil
}

func (f *fakeGhostfolio) DeleteBalance(_ context.Context, id string) error {
	f.calls = append(f.calls, "drop balance")
	f.balances = slices.DeleteFunc(f.balances, func(o ghostfolio.Balance) bool { return o.ID == id })
	return nil
}

// TestSync runs the reconcile loop over the synthetic record and a fake
// Ghostfolio: the first sync creates the owned accounts and imports, the
// second changes nothing but the prices, a manual edit is reverted, a
// removed transaction is deleted, and an account left with nothing is
// emptied with a filtered bulk delete (D-4, D-64).
func TestSync(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	record := syntheticRecord()
	g := &fakeGhostfolio{ghostfolioModel: newModel()}
	s := ghostfolio.NewSyncer(record, g, instance, nil)
	steps := []struct {
		name      string
		before    func()
		want      ghostfolio.Report
		wantCalls string
	}{
		{
			name: "first sync", want: ghostfolio.Report{AccountsCreated: 2, Imported: 3, BalancesSet: 3},
			wantCalls: "login version user accounts create account create account dry run 3 import 3 set balance set balance set balance",
		},
		{
			name: "nothing changed: only the prices are sent", want: ghostfolio.Report{},
			wantCalls: "login version user accounts activities read balances read balances dry run 0 import 0",
		},
		{
			name: "a manual edit is reverted",
			before: func() {
				i := slices.IndexFunc(g.activities, func(a ghostfolio.Activity) bool { return a.Comment == comment("bonds", "buy-1") })
				g.activities[i].Quantity = g.activities[i].Quantity.Add(dec(t, "1"))
			},
			want:      ghostfolio.Report{Imported: 1, Deleted: 1},
			wantCalls: "login version user accounts activities read balances read balances dry run 1 import 1 delete",
		},
		{
			name:      "a removed transaction is deleted",
			before:    func() { record.withoutBond("fee-1") },
			want:      ghostfolio.Report{Deleted: 1, BalancesDeleted: 1},
			wantCalls: "login version user accounts activities read balances read balances dry run 0 import 0 delete drop balance",
		},
		{
			name: "an account left with nothing is emptied",
			before: func() {
				record.withoutBond("open-1")
				record.withoutBond("buy-1")
			},
			want:      ghostfolio.Report{AccountsCleared: 1, BalancesDeleted: 1},
			wantCalls: "login version user accounts activities read balances read balances bulk delete drop balance",
		},
	}
	for _, st := range steps {
		if st.before != nil {
			st.before()
		}
		g.calls = nil
		got, err := s.Sync(ctx)
		if err != nil {
			t.Fatalf("%s: Sync: %v", st.name, err)
		}
		if diff := cmp.Diff(st.want, got); diff != "" {
			t.Errorf("%s: report (-want +got):\n%s", st.name, diff)
		}
		if calls := strings.Join(g.calls, " "); calls != st.wantCalls {
			t.Errorf("%s: calls\n got %s\nwant %s", st.name, calls, st.wantCalls)
		}
	}
}

// TestSyncEmptiesDeletedAccounts checks that the owned account of an account
// that was deleted from the record (D-120) is emptied, and that the owner's
// own accounts and activities stay.
func TestSyncEmptiesDeletedAccounts(t *testing.T) {
	t.Parallel()
	record := syntheticRecord()
	// The account's ID is the one the core makes from its name.
	const id = "synthetic-bonds"
	record.accounts[0].Id = id
	record.transactions[id], record.valuations[id], record.through[id] = record.transactions[bondAccount], record.valuations[bondAccount], record.through[bondAccount]
	g := &fakeGhostfolio{ghostfolioModel: newModel()}
	s := ghostfolio.NewSyncer(record, g, instance, nil)
	own := len(g.activities)
	if _, err := s.Sync(t.Context()); err != nil {
		t.Fatalf("first Sync: %v", err)
	}
	record.accounts = record.accounts[1:]
	got, err := s.Sync(t.Context())
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if diff := cmp.Diff(ghostfolio.Report{AccountsCleared: 1, BalancesDeleted: 2}, got); diff != "" {
		t.Errorf("report (-want +got):\n%s", diff)
	}
	if len(g.activities) != own {
		t.Errorf("%d activities left, want the owner's own %d", len(g.activities), own)
	}
	if got, err = s.Sync(t.Context()); err != nil || !cmp.Equal(ghostfolio.Report{}, got) {
		t.Errorf("Sync again = %+v, %v; want no change", got, err)
	}
}

// TestLeftovers checks which Ghostfolio accounts count as left over: those
// whose ID the view derives from their name, alone or as another currency's
// cash, that the record no longer has.
func TestLeftovers(t *testing.T) {
	t.Parallel()
	usd := cur(t, "USD")
	existing := []ghostfolio.Account{
		{ID: ghostfolio.AccountUUID(instance, "old-bonds"), Name: "Old bonds", Currency: cur(t, "PLN")},
		{ID: ghostfolio.AccountUUID(instance, "old-bonds_2"), Name: "Old bonds"},
		{ID: ghostfolio.CashAccountUUID(instance, "old-bonds", usd), Name: ghostfolio.CashAccountName("Old bonds", usd), Currency: usd},
		{ID: ghostfolio.AccountUUID(instance, "kept"), Name: "Kept"},
		{ID: ghostfolio.AccountUUID("another-view", "old-bonds"), Name: "Old bonds"},
		{ID: "00000000-0000-4000-8000-000000000001", Name: "Old bonds"},
		{ID: "00000000-0000-4000-8000-000000000002"},
	}
	desired := ghostfolio.Desired{Accounts: existing[3:4]}
	want := []string{existing[0].ID, existing[1].ID, existing[2].ID}
	if diff := cmp.Diff(want, ghostfolio.Leftovers(instance, existing, &desired)); diff != "" {
		t.Errorf("Leftovers (-want +got):\n%s", diff)
	}
	if got := ghostfolio.Leftovers(instance, existing, &ghostfolio.Desired{}); got != nil {
		t.Errorf("Leftovers while the record lists no account = %v, want none", got)
	}
}

// TestSyncKeepsEverythingWithoutAccounts checks that a sync empties nothing
// while the record lists no account, as it does for a view installed again
// whose grants ended.
func TestSyncKeepsEverythingWithoutAccounts(t *testing.T) {
	t.Parallel()
	record := syntheticRecord()
	const id = "synthetic-bonds"
	record.accounts[0].Id = id
	record.transactions[id], record.valuations[id], record.through[id] = record.transactions[bondAccount], record.valuations[bondAccount], record.through[bondAccount]
	g := &fakeGhostfolio{ghostfolioModel: newModel()}
	s := ghostfolio.NewSyncer(record, g, instance, nil)
	if _, err := s.Sync(t.Context()); err != nil {
		t.Fatalf("first Sync: %v", err)
	}
	held := len(g.activities)
	record.accounts = nil
	if got, err := s.Sync(t.Context()); err != nil || !cmp.Equal(ghostfolio.Report{}, got) || len(g.activities) != held {
		t.Errorf("Sync without accounts = %+v, %v with %d activities left; want no change to the %d", got, err, len(g.activities), held)
	}
}

// TestSyncRefuses checks the syncs that change nothing: with the
// restricted view on, and when a dry run shows a duplicate.
func TestSyncRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		fake      fakeGhostfolio
		wantErr   error
		wantCalls string
	}{
		{"restricted view", fakeGhostfolio{restricted: true}, ghostfolio.ErrRestrictedView, "login version user"},
		{"a dry run with a duplicate", fakeGhostfolio{duplicateDrys: true}, ghostfolio.ErrPreviewMismatch, "login version user accounts create account create account dry run 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := tt.fake
			_, err := ghostfolio.NewSyncer(syntheticRecord(), &g, instance, map[ledger.ISIN]ghostfolio.Listing{}).Sync(t.Context())
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Sync = %v, want %v", err, tt.wantErr)
			}
			if calls := strings.Join(g.calls, " "); calls != tt.wantCalls {
				t.Errorf("calls\n got %s\nwant %s", calls, tt.wantCalls)
			}
			if len(g.activities) != 0 {
				t.Errorf("%d activities written", len(g.activities))
			}
		})
	}
}

// rekeyRecord moves every posting and valuation of f's synthetic bond to
// the ISIN isin, as the core's re-key of a provisional ISIN does (D-214).
func (f *fakeRecord) rekeyRecord(isin string) {
	for _, txs := range f.transactions {
		for _, tx := range txs {
			for _, p := range tx.GetPostings() {
				if in := p.GetBook().GetInstrument(); in.GetSymbol() == "EDO0136" {
					in.Isin = isin
				}
			}
		}
	}
	for _, vals := range f.valuations {
		for _, v := range vals {
			v.Instrument.Isin = isin
		}
	}
}

// TestSyncAfterRekey syncs a bond held under its provisional ISIN, then
// again once the core re-keyed it to the registry's (D-214): the bond's
// MANUAL asset is derived from the instance and its series code, never
// its ISIN (D-64), and its activities' comments name the transaction keys,
// which the re-key keeps, so the second sync imports and deletes nothing
// and leaves no duplicate.
func TestSyncAfterRekey(t *testing.T) {
	t.Parallel()
	record := syntheticRecord()
	record.rekeyRecord("PLEDO0136009")
	g := &fakeGhostfolio{ghostfolioModel: newModel()}
	s := ghostfolio.NewSyncer(record, g, instance, nil)
	if _, err := s.Sync(t.Context()); err != nil {
		t.Fatalf("first Sync: %v", err)
	}
	before := slices.Clone(g.activities)
	record.rekeyRecord(isinPL)
	g.calls = nil
	got, err := s.Sync(t.Context())
	if err != nil {
		t.Fatalf("Sync after the re-key: %v", err)
	}
	if diff := cmp.Diff(ghostfolio.Report{}, got); diff != "" {
		t.Errorf("report after the re-key (-want +got):\n%s", diff)
	}
	if calls := strings.Join(g.calls, " "); strings.Contains(calls, "delete") || !strings.Contains(calls, "import 0") {
		t.Errorf("calls after the re-key: %s; want no import and no delete", calls)
	}
	if diff := cmp.Diff(before, g.activities); diff != "" {
		t.Errorf("activities after the re-key (-before +after):\n%s", diff)
	}
}

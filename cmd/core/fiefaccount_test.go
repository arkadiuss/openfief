package main

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// proposeOn proposes a fief of 5,000 PLN on the account, none when it is empty.
func (f *ledgerFixture) proposeOn(t *testing.T, id fiefs.ID, account ledger.AccountID) error {
	t.Helper()
	l, err := fiefs.NewLease(zloty(t, "5000"))
	noErr(t, "the lease", err)
	return f.fiefs.Propose(t.Context(), &fiefsapp.Proposal{ID: id, Agent: "agent-1", Sleeve: "sleeve-1", Thesis: fiefThesis, Lease: l, Account: account}) //nolint:wrapcheck // the test reads its own error
}

// wantAccount checks the account stored with the fief.
func (f *ledgerFixture) wantAccount(t *testing.T, id fiefs.ID, want ledger.AccountID) {
	t.Helper()
	if got := f.get(t, id).Fief.Account; got != want {
		t.Errorf("%s names the account %q, want %q", id, got, want)
	}
}

// TestProposalNamesItsAccount checks that a proposal has the account it names, waits for
// the owner's approval to name one otherwise, also when its sleeve has only one, and is
// refused with none, with one of another sleeve, or while they aren't known (D-285).
func TestProposalNamesItsAccount(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	noErr(t, "proposing beside several", f.proposeOn(t, "several", ""))
	f.wantAccount(t, "several", "")
	noErr(t, "proposing on one of them", f.proposeOn(t, "named", "account-2"))
	f.wantAccount(t, "named", "account-2")
	if err := f.proposeOn(t, "other", "account-9"); !errors.Is(err, fiefs.ErrAccountSleeve) {
		t.Errorf("proposing on another sleeve's account: %v, want ErrAccountSleeve", err)
	}
	f.sources.accounts = f.sources.accounts[:1]
	noErr(t, "proposing with one account", f.proposeOn(t, "only", ""))
	f.wantAccount(t, "only", "")
	f.sources.accounts = nil
	if err := f.proposeOn(t, "none", ""); !errors.Is(err, fiefs.ErrNoAccount) {
		t.Errorf("proposing with no account: %v, want ErrNoAccount", err)
	}
	f.sources.down = "accounts"
	if err := f.proposeOn(t, "down", ""); !errors.Is(err, errSourceDown) {
		t.Errorf("proposing with the accounts unknown: %v, want it refused", err)
	}
	if n := one[int](t, f, "SELECT count(*) FROM fiefs.fief"); n != 3 {
		t.Errorf("%d fiefs are stored, want the three proposed", n)
	}
}

// TestOwnerLearnsWhichAccountToSign checks what the approval has to name: the fief's own
// account, or the only one that allows the mode (D-285).
func TestOwnerLearnsWhichAccountToSign(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	noErr(t, "proposing", f.proposeOn(t, "open", ""))
	noErr(t, "proposing on an account", f.proposeOn(t, "named", "account-2"))
	for _, tt := range []struct {
		fief fiefs.ID
		mode fiefs.Mode
		want ledger.AccountID
		err  error
	}{
		{"open", fiefs.ModeAutotrade, "", fiefs.ErrAccountNeeded},
		{"open", fiefs.ModeManual, manualAccount, nil},
		{"open", "", "", fiefs.ErrInvalidFief},
		{"named", fiefs.ModeAutotrade, "account-2", nil},
		{"named", fiefs.ModeManual, "", fiefs.ErrModeConnection},
		{"unknown", fiefs.ModeManual, "", fiefsapp.ErrUnknownFief},
	} {
		if got, err := f.fiefs.AccountFor(t.Context(), tt.fief, tt.mode); got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("the account of %s in mode %q is %q, %v; want %q, %v", tt.fief, tt.mode, got, err, tt.want, tt.err)
		}
	}
}

// TestAccountAddedAfterTheProposalCanBePicked has the owner add a trading account to a
// sleeve that had only one, by hand, when the fief was proposed: they can approve the fief
// on the new one (D-285).
func TestAccountAddedAfterTheProposalCanBePicked(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.sources.accounts = []fiefs.SleeveAccount{{ID: manualAccount, Connection: fiefs.ConnectionNone}}
	noErr(t, "proposing", f.proposeOn(t, "fief-1", ""))
	f.sources.accounts = append(f.sources.accounts, fiefs.SleeveAccount{ID: "account-1", Connection: fiefs.ConnectionTrading})
	got, err := f.fiefs.AccountFor(t.Context(), "fief-1", fiefs.ModeAutotrade)
	noErr(t, "finding the account to sign", err)
	if got != "account-1" {
		t.Errorf("the account to sign is %q, want the new one", got)
	}
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)))
	f.wantAccount(t, "fief-1", "account-1")
}

// TestApprovalNamesTheAccount checks that an approval with no account, another sleeve's,
// or one that doesn't allow the mode is refused, and that one approval isn't another
// account's (D-285).
func TestApprovalNamesTheAccount(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	noErr(t, "proposing", f.proposeOn(t, "fief-1", ""))
	on := terms(fiefs.ModeAutotrade)
	for account, want := range map[ledger.AccountID]error{"": fiefs.ErrAccountNeeded, "account-9": fiefs.ErrAccountSleeve, manualAccount: fiefs.ErrModeConnection} {
		on.Account = account
		if err := f.fiefs.Approve(t.Context(), "fief-1", on); !errors.Is(err, want) {
			t.Errorf("approving on %q: %v, want %v", account, err, want)
		}
	}
	f.wantAccount(t, "fief-1", "")
	on.Account = "account-2"
	for range 2 {
		noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-1", on))
	}
	f.wantAccount(t, "fief-1", "account-2")
	on.Account = "account-1"
	if err := f.fiefs.Approve(t.Context(), "fief-1", on); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
		t.Errorf("approving another account on the same approval: %v, want ErrApprovalUsed", err)
	}
}

// TestNothingMovesAFiefToAnotherAccount checks that the account stays when the approval
// that named it is voided, and that the database refuses to change it (D-285).
func TestNothingMovesAFiefToAnotherAccount(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	noErr(t, "proposing", f.proposeOn(t, "fief-1", ""))
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)))
	_, err := ownerKills(t.Context(), f.ledger, fiefsapp.Scope{})
	noErr(t, "killing", err)
	noErr(t, "clearing", f.clear(t, fiefsapp.Scope{}, newApproval()))
	other := terms(fiefs.ModeAutotrade)
	other.Account = "account-2"
	if err := f.fiefs.Approve(t.Context(), "fief-1", other); !errors.Is(err, fiefs.ErrAccountFixed) {
		t.Errorf("approving another account after a voided approval: %v, want ErrAccountFixed", err)
	}
	for _, to := range []string{"account-2", ""} {
		if _, err := f.pool.Exec(t.Context(), "UPDATE fiefs.fief SET account_id = $1 WHERE fief_id = 'fief-1'", to); err == nil {
			t.Errorf("the database moved the fief to the account %q", to)
		}
	}
	f.wantAccount(t, "fief-1", "account-1")
}

// TestAccountsFiefsStayWithinItsCash checks the lease check of one account (D-285): what
// its fiefs still have to spend counts, a holding's cost doesn't, another account's fiefs
// don't, and a raise is checked as a new fief is. Nothing passes while the cash isn't
// known.
func TestAccountsFiefsStayWithinItsCash(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ctx := t.Context()
	f.on["fief-2"] = "account-2"
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.propose(t, "fief-3", "3000")
	approve := func() error { return f.fiefs.Approve(ctx, "fief-3", terms(fiefs.ModeAutotrade)) }
	// The open order's money is still in the account.
	f.sources.accountCash["account-1"] = zloty(t, "7999")
	if err := approve(); !errors.Is(err, fiefs.ErrAccountCash) {
		t.Errorf("approving beside an open order: %v, want ErrAccountCash", err)
	}
	// 10 units at 100 PLN and the fee of 1 left the account and the lease alike.
	_, err := f.fill(t, i.ID, f.fillOf(t, "exec-1", 10))
	noErr(t, "filling", err)
	f.sources.accountCash["account-1"] = zloty(t, "6998.99")
	if err = approve(); !errors.Is(err, fiefs.ErrAccountCash) {
		t.Errorf("approving a grosz past the cash: %v, want ErrAccountCash", err)
	}
	f.sources.down = "account cash"
	if err = approve(); !errors.Is(err, errSourceDown) {
		t.Errorf("approving with the account's cash unknown: %v, want it refused", err)
	}
	f.sources.down = ""
	f.sources.accountCash["account-1"] = zloty(t, "6999")
	noErr(t, "approving exactly the cash", approve())
	change := func(id fiefs.ID, to string) error {
		l, bad := fiefs.NewLease(zloty(t, to))
		noErr(t, "the lease", bad)
		return f.fiefs.ChangeLease(ctx, id, l, newApproval())
	}
	if err = change("fief-1", "5001"); !errors.Is(err, fiefs.ErrAccountCash) {
		t.Errorf("raising past the account's cash: %v, want ErrAccountCash", err)
	}
	f.sources.accountCash["account-1"] = zloty(t, "0")
	noErr(t, "lowering, whatever the cash", change("fief-1", "4000"))
	noErr(t, "raising on another account", change("fief-2", "6000"))
	f.sources.accountCash["account-1"] = zloty(t, "6000")
	noErr(t, "raising into what the lower lease gave back", change("fief-1", "4001"))
}

// TestAccountsLeasesAndCashAreOfOneMoment has the account's fiefs change each time its
// cash is read: the approval is refused, since the two were never of one moment.
func TestAccountsLeasesAndCashAreOfOneMoment(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.propose(t, "fief-2", "5000")
	f.sources.onAccountCash = func() { f.exec(t, "UPDATE fiefs.fief SET version = version + 1 WHERE fief_id = 'fief-1'") }
	if err := f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)); !errors.Is(err, fiefsapp.ErrAccountBusy) {
		t.Errorf("approving while the account keeps changing: %v, want ErrAccountBusy", err)
	}
	f.sources.onAccountCash = nil
	noErr(t, "approving when it stands still", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
}

// TestConcurrentApprovalsNeverPassTheAccountsCash approves fiefs and raises a lease on
// one account at once, from two sleeves, so that the sleeves' locks don't order them: the
// account's cash is enough for one, and one passes (D-285).
func TestConcurrentApprovalsNeverPassTheAccountsCash(t *testing.T) {
	t.Parallel()
	const runs, proposals = 10, 6
	f := newLedgerFixture(t)
	f.open(t, "raised", "1000", fiefs.ModeAutotrade)
	f.sources.accountCash["account-1"] = zloty(t, "6000")
	lease := func(amount string) fiefs.Lease {
		l, err := fiefs.NewLease(zloty(t, amount))
		noErr(t, "the lease", err)
		return l
	}
	higher := lease("6000")
	for run := range runs {
		ids := make([]fiefs.ID, proposals)
		for i := range ids {
			ids[i] = fiefs.ID(fmt.Sprintf("fief-%d-%d", run, i))
			f.proposeOf(t, ids[i], "agent-1", fiefsapp.SleeveID(fmt.Sprintf("sleeve-%d", i%2+1)))
		}
		errs := make([]error, proposals+1)
		atOnce(proposals+1, func(i int) {
			if i == proposals {
				errs[i] = f.fiefs.ChangeLease(t.Context(), "raised", higher, newApproval())
				return
			}
			errs[i] = f.fiefs.Approve(t.Context(), ids[i], terms(fiefs.ModeAutotrade))
		})
		passed := 0
		for i, err := range errs {
			switch {
			case err == nil && i == proposals:
				passed++
				noErr(t, "lowering", f.fiefs.ChangeLease(t.Context(), "raised", lease("1000"), newApproval()))
			case err == nil:
				passed++
				noErr(t, "expiring", f.fiefs.Expire(t.Context(), ids[i]))
			case !errors.Is(err, fiefs.ErrAccountCash):
				t.Errorf("run %d: %v, want ErrAccountCash", run, err)
			}
		}
		if passed != 1 {
			t.Errorf("run %d: %d of the approvals passed, want 1", run, passed)
		}
	}
}

// TestReapprovalStaysWithinTheAccountsCash checks that a suspended fief is active again
// only while its account covers what its fiefs have left to spend, with what a top-up gives
// back, or without one (D-285), and that a repeat on the same approval asks nothing again.
func TestReapprovalStaysWithinTheAccountsCash(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "3000", fiefs.ModeAutotrade)
	f.sellAt(t, "lost", "95")
	lost := f.get(t, "fief-1")
	// 10 units bought at 100 PLN and sold at 95, with a fee of 1 each time.
	if left := lost.Fief.Budget.LeftToSpend(); !left.Equal(zloty(t, "4948")) {
		t.Fatalf("the fief has %v left to spend, want 4,948 PLN", left)
	}
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	reapprove := func(cash, topUp string, by fiefs.Approval) error {
		f.sources.accountCash["account-1"] = zloty(t, cash)
		_, err = f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: by, TopUp: zloty(t, topUp)})
		return err //nolint:wrapcheck // the test reads the ledger's own error
	}
	if err = reapprove("7947.99", "0", newApproval()); !errors.Is(err, fiefs.ErrAccountCash) {
		t.Errorf("reapproving a grosz past the cash: %v, want ErrAccountCash", err)
	}
	if err = reapprove("7999.99", "52", newApproval()); !errors.Is(err, fiefs.ErrAccountCash) {
		t.Errorf("topping up a grosz past the cash: %v, want ErrAccountCash", err)
	}
	f.sources.down = "account cash"
	if err = reapprove("8000", "0", newApproval()); !errors.Is(err, errSourceDown) {
		t.Errorf("reapproving with the account's cash unknown: %v, want it refused", err)
	}
	f.sources.down = ""
	if s := f.get(t, "fief-1").Fief.State; s != fiefs.StateSuspended {
		t.Fatalf("the refused fief is %s, want it suspended", s)
	}
	noErr(t, "reapproving at exactly the cash", reapprove("7948", "0", newApproval()))
	_, err = f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending again", err)
	by := newApproval()
	noErr(t, "topping up to exactly the cash", reapprove("8000", "52", by))
	noErr(t, "repeating it", reapprove("0", "52", by))
}

// TestReapprovalWaitsForAnApproval tops a suspended fief up while a fief of another sleeve
// is being approved on the same account and has read its cash: the top-up waits for it,
// and is then refused, since the cash covers only one of the two (D-285).
func TestReapprovalWaitsForAnApproval(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.sellAt(t, "lost", "95")
	_, err := f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	f.proposeOf(t, "fief-2", "agent-2", "sleeve-2")
	f.sources.accountCash["account-1"] = zloty(t, "9999")
	toppedUp := make(chan error, 1)
	var once sync.Once
	f.sources.onAccountCash = func() {
		once.Do(func() {
			go func() {
				_, err := f.ledger.Reapprove(t.Context(), "fief-1", &fiefs.Reactivation{Approval: newApproval(), TopUp: zloty(t, "52")})
				toppedUp <- err
			}()
			f.until(t, `SELECT EXISTS (SELECT FROM pg_locks JOIN pg_database d ON d.oid = database
				WHERE locktype = 'advisory' AND NOT granted AND datname = current_database())`)
		})
	}
	noErr(t, "approving", f.fiefs.Approve(t.Context(), "fief-2", terms(fiefs.ModeAutotrade)))
	if err := <-toppedUp; !errors.Is(err, fiefs.ErrAccountCash) {
		t.Errorf("topping up once the other fief is approved: %v, want ErrAccountCash", err)
	}
}

// TestLeftToSpendIsAddedUpAsTheDomainSays checks the store's sum of what an account's
// fiefs have left to spend against the domain's own figure, over each way it changes.
func TestLeftToSpendIsAddedUpAsTheDomainSays(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "3000", fiefs.ModeAutotrade)
	check := func(after string) {
		t.Helper()
		want := kernel.Decimal{}
		for _, id := range []fiefs.ID{"fief-1", "fief-2"} {
			r := f.get(t, id)
			want = want.Add(r.Fief.Budget.LeftToSpend().Amount())
		}
		got, err := f.store.LeftToSpend(t.Context(), "account-1", zloty(t, "1").Currency(), "")
		noErr(t, "adding up", err)
		if got.Total.Amount().Cmp(want) != 0 {
			t.Errorf("after %s the store adds up %v, want %s", after, got.Total, want)
		}
	}
	check("opening")
	f.sellAt(t, "lost", "95")
	check("a loss")
	f.route(t, "fief-2", "buy-2", execution.SideBuy, 3)
	check("an open order")
	_, err := f.fill(t, "buy-2", f.fillOf(t, "exec-2", 2))
	noErr(t, "filling", err)
	check("a partial fill")
	_, err = f.ledger.Suspend(t.Context(), "fief-2", fiefs.SuspensionReconciliation)
	noErr(t, "suspending", err)
	check("a suspension")
}

// TestFirstOrderIsOnTheFiefsAccount checks that already a fief's first order and first
// fill have to be on the account it names: the order is refused elsewhere and the fill
// kept (D-285).
func TestFirstOrderIsOnTheFiefsAccount(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	i := f.route(t, "fief-1", "buy-1", execution.SideBuy, 2)
	elsewhere := orderOf(&i)
	elsewhere.Account = "account-2"
	if _, err := f.ledger.Accept(t.Context(), i.ID, elsewhere); !errors.Is(err, executionapp.ErrOtherAccount) {
		t.Errorf("accepting the first order on another account: %v, want ErrOtherAccount", err)
	}
	booked, err := f.ledger.Fill(t.Context(), i.ID, elsewhere, f.fillOf(t, "exec-1", 1))
	noErr(t, "filling", err)
	if booked.Unbooked != executionapp.WhyOtherAccount {
		t.Errorf("the fill on another account is kept as %q, want other_account", booked.Unbooked)
	}
}

// TestStoredAccounts checks that the gateway takes a fief's account from what is stored
// with it: none for a fief that names none or whose account has no trading connection.
func TestStoredAccounts(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.on["fief-2"] = "account-2"
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.open(t, "fief-2", "5000", fiefs.ModeAutotrade)
	f.open(t, "by-hand", "5000", fiefs.ModeManual)
	noErr(t, "proposing", f.proposeOn(t, "proposed", ""))
	trading := []ledger.AccountID{"account-1", "account-2"}
	accounts, err := executionapp.NewStoredAccounts(f.store, func() []ledger.AccountID { return trading })
	noErr(t, "the accounts", err)
	for id, want := range map[fiefs.ID]struct {
		account ledger.AccountID
		err     error
	}{
		"fief-1": {"account-1", nil}, "fief-2": {"account-2", nil},
		"by-hand": {"", executionapp.ErrNoConnection}, "proposed": {"", executionapp.ErrAccountMissing}, "unknown": {"", fiefsapp.ErrUnknownFief},
	} {
		if got, err := accounts.Account(t.Context(), id); got != want.account || !errors.Is(err, want.err) {
			t.Errorf("the account of %s is %q, %v; want %q, %v", id, got, err, want.account, want.err)
		}
	}
	trading = trading[:1]
	if got, err := accounts.Account(t.Context(), "fief-2"); err != nil || got != "account-2" {
		t.Errorf("the account of a fief that trades by a missing connection is %q, %v; want it still", got, err)
	}
	if got := accounts.Trading(); len(got) != len(trading) {
		t.Errorf("%d accounts trade, want %d", len(got), len(trading))
	}
	if _, err := executionapp.NewStoredAccounts(f.store, nil); err == nil {
		t.Error("the accounts are made with no trading connections")
	}
}

// TestAccountMigration checks what the migration does with the fiefs already stored
// (D-161): a proposed and a closed one stay without an account and the owner picks the
// first's, and one that is open makes it fail and change nothing, until it is over.
func TestAccountMigration(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.byHand = true
	ctx := t.Context()
	// The schema as it was before the migration.
	f.exec(t, "DROP TABLE fiefs.book, fiefs.day_value, fiefs.rule_set, fiefs.agent_image, fiefs.kill_signature, fiefs.revocation_signature", "DROP TRIGGER fief_account_stays ON fiefs.fief", "ALTER TABLE fiefs.fief DROP COLUMN account_id CASCADE",
		"ALTER TABLE fiefs.fief DROP COLUMN thesis_version CASCADE, DROP COLUMN thesis_sha256 CASCADE",
		"ALTER TABLE fiefs.decision DROP COLUMN thesis_version CASCADE, DROP COLUMN agent_uid CASCADE",
		"DELETE FROM fiefs.schema_migrations WHERE version >= 2",
		`INSERT INTO fiefs.fief (fief_id, agent_id, sleeve_id, thesis_id, version, state, mode, suspension, drawdown_limit, currency, lease, gains,
				reserved, cost, exit_reserve, shortfall, created_at, changed_at)
			SELECT state, 'agent-1', 'sleeve-1', 'thesis-1', 1, state, mode, '', CASE mode WHEN '' THEN 0 ELSE 20 END, 'PLN', 5000,
				CASE mode WHEN '' THEN '' ELSE 'sweep' END, 0, 0, 0, 0, now(), now()
			FROM (VALUES ('proposed', ''), ('closed', ''), ('active', 'autotrade')) AS f (state, mode)`)
	if err := fiefspg.Migrate(ctx, f.pool); codeOf(err) != "23001" {
		t.Fatalf("migrating with an active fief: %v, want it refused", err)
	}
	if n := one[int](t, f, `SELECT (SELECT count(*) FROM fiefs.schema_migrations WHERE version = 2)
		+ (SELECT count(*) FROM information_schema.columns WHERE table_schema = 'fiefs' AND table_name = 'fief' AND column_name = 'account_id')`); n != 0 {
		t.Error("the refused migration left something behind")
	}
	f.exec(t, "UPDATE fiefs.fief SET state = 'closed' WHERE fief_id = 'active'")
	noErr(t, "migrating", fiefspg.Migrate(ctx, f.pool))
	for _, id := range []fiefs.ID{"proposed", "closed", "active"} {
		f.wantAccount(t, id, "")
	}
	noErr(t, "approving the proposed fief", f.fiefs.Approve(ctx, "proposed", terms(fiefs.ModeAutotrade)))
	f.wantAccount(t, "proposed", "account-1")
}

// TestLoweringToDraftOnlyWaitsForNoAccount lowers a fief to draft_only while its account's
// connection can't be read, isn't known, or the account has left the sleeve (D-269), on an
// approval and without one: its waiting intent is released, and the approval is used.
func TestLoweringToDraftOnlyWaitsForNoAccount(t *testing.T) {
	t.Parallel()
	for name, breaks := range map[string]func(*ledgerSources){
		"can't be read": func(s *ledgerSources) { s.down = "accounts" },
		"isn't known":   func(s *ledgerSources) { s.accounts = []fiefs.SleeveAccount{{ID: "account-1"}} },
		"has left":      func(s *ledgerSources) { s.accounts = nil },
	} {
		for _, by := range []fiefs.Approval{"", newApproval()} {
			t.Run(fmt.Sprintf("%s, approved %t", name, by != ""), func(t *testing.T) {
				t.Parallel()
				f := newLedgerFixture(t)
				f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
				f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
				breaks(f.sources)
				f.lowersToDraftOnly(t, by)
				if by == "" {
					return
				}
				if _, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeApproveEach, by); !errors.Is(err, fiefsapp.ErrApprovalUsed) {
					t.Errorf("another change on the approval: %v, want ErrApprovalUsed", err)
				}
			})
		}
	}
}

// lowersToDraftOnly lowers fief-1, whose account isn't known, twice on the approval by, and
// checks that its intent is released and that it can't be raised.
func (f *ledgerFixture) lowersToDraftOnly(t *testing.T, by fiefs.Approval) {
	t.Helper()
	if _, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeAutotrade, newApproval()); err == nil {
		t.Error("the mode is raised with the connection unknown")
	}
	for range 2 {
		_, err := f.ledger.ChangeMode(t.Context(), "fief-1", fiefs.ModeDraftOnly, by)
		noErr(t, "lowering", err)
	}
	if got := f.get(t, "fief-1").Fief.Mode; got != fiefs.ModeDraftOnly {
		t.Errorf("the mode is %s, want draft_only", got)
	}
	if got := one[string](t, f, "SELECT state FROM execution.intent"); got != "released" {
		t.Errorf("the intent is %s, want it released", got)
	}
}

package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// TestChooseAccount checks which account a fief names (D-285): the only one that can
// take it, the owner's pick of several, and none when no account can.
func TestChooseAccount(t *testing.T) {
	t.Parallel()
	const trading, none = fiefs.ConnectionTrading, fiefs.ConnectionNone
	a, b, manual := fiefs.SleeveAccount{ID: "a", Connection: trading}, fiefs.SleeveAccount{ID: "b", Connection: trading}, fiefs.SleeveAccount{ID: "m", Connection: none}
	unknown := fiefs.SleeveAccount{ID: "u"}
	tests := []struct {
		name  string
		of    []fiefs.SleeveAccount
		named ledger.AccountID
		mode  fiefs.Mode
		want  ledger.AccountID
		err   error
	}{
		{"the only account", []fiefs.SleeveAccount{a}, "", "", "a", nil},
		{"the only account, for a mode", []fiefs.SleeveAccount{a}, "", fiefs.ModeAutotrade, "a", nil},
		{"the only one without a connection", []fiefs.SleeveAccount{a, b, manual}, "", fiefs.ModeManual, "m", nil},
		{"the only one with a connection", []fiefs.SleeveAccount{a, manual}, "", fiefs.ModeApproveEach, "a", nil},
		{"several", []fiefs.SleeveAccount{a, b}, "", fiefs.ModeAutotrade, "", fiefs.ErrAccountNeeded},
		{"several, for a mode of either connection", []fiefs.SleeveAccount{a, manual}, "", fiefs.ModeDraftOnly, "", fiefs.ErrAccountNeeded},
		{"several, with no mode yet", []fiefs.SleeveAccount{a, manual}, "", "", "", fiefs.ErrAccountNeeded},
		{"one of several, picked", []fiefs.SleeveAccount{a, b}, "b", fiefs.ModeAutotrade, "b", nil},
		{"one picked before the mode", []fiefs.SleeveAccount{a, unknown}, "u", "", "u", nil},
		{"one picked beside one that isn't known", []fiefs.SleeveAccount{a, unknown}, "a", fiefs.ModeAutotrade, "a", nil},
		{"no account", nil, "", "", "", fiefs.ErrNoAccount},
		{"none that allows the mode", []fiefs.SleeveAccount{a, b}, "", fiefs.ModeManual, "", fiefs.ErrNoAccount},
		{"one of another sleeve", []fiefs.SleeveAccount{a, b}, "c", "", "", fiefs.ErrAccountSleeve},
		{"one picked with no account", nil, "c", "", "", fiefs.ErrAccountSleeve},
		{"one that doesn't allow the mode", []fiefs.SleeveAccount{a, manual}, "a", fiefs.ModeManual, "", fiefs.ErrModeConnection},
		{"one whose connection isn't known", []fiefs.SleeveAccount{a, unknown}, "", fiefs.ModeAutotrade, "", fiefs.ErrUnknownConnection},
		{"an unknown mode", []fiefs.SleeveAccount{a}, "", "yolo", "", fiefs.ErrInvalidFief},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := fiefs.ChooseAccount(tt.of, tt.named, tt.mode)
			if got.ID != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("ChooseAccount = %q, %v; want %q, %v", got.ID, err, tt.want, tt.err)
			}
		})
	}
}

// TestAccountNeverChanges checks that an approval names the fief's account, the one it
// names already if it does, and that the account stays through all that follows, a
// voided approval included (D-285).
func TestAccountNeverChanges(t *testing.T) {
	t.Parallel()
	on := func(account ledger.AccountID) *fiefs.Terms {
		return &fiefs.Terms{Approval: "passkey-0", Thesis: thesisText(), Account: account, Connection: fiefs.ConnectionTrading, Mode: fiefs.ModeAutotrade, DrawdownLimit: percent(20)}
	}
	proposed := fiefIn(t, fiefs.StateProposed)
	if _, err := proposed.Approve(on("")); !errors.Is(err, fiefs.ErrAccountNeeded) {
		t.Errorf("approving without an account: %v, want ErrAccountNeeded", err)
	}
	named := *proposed
	named.Account = "account-2"
	voided := then(t)(then(t)(proposed.Approve(on("account-2"))).VoidApproval(fiefs.VoidingKill))
	for name, f := range map[string]*fiefs.Fief{"named in the proposal": &named, "named by a voided approval": voided} {
		if _, err := f.Approve(on("account-1")); !errors.Is(err, fiefs.ErrAccountFixed) {
			t.Errorf("%s: approving on another account: %v, want ErrAccountFixed", name, err)
		}
		active := then(t)(then(t)(f.Approve(on("account-2"))).Activate())
		revoked := then(t)(active.Revoke(owner(t)))
		if active.Account != "account-2" || revoked.Account != "account-2" {
			t.Errorf("%s: the fief is on %q and then on %q, want account-2", name, active.Account, revoked.Account)
		}
	}
}

// TestLeftToSpend checks what of a lease the account's cash still has to cover: a
// reservation isn't spent, a holding and a loss are (D-285).
func TestLeftToSpend(t *testing.T) {
	t.Parallel()
	fresh := fiefIn(t, fiefs.StateActive).Budget
	waiting := reserved(t, fiefIn(t, fiefs.StateActive), "10").Budget
	holding := buy(t, &fresh, 1, "100", "0")
	tests := []struct {
		name   string
		budget *fiefs.Budget
		want   string
	}{
		{"a new lease", &fresh, "5000"},
		{"with an open reservation", &waiting, "5000"},
		{"with a holding", &holding, "4900"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.budget.LeftToSpend(); !got.Equal(pln(t, tt.want)) {
				t.Errorf("LeftToSpend = %v; want %s PLN", got, tt.want)
			}
		})
	}
}

// TestCheckAccountCash checks the lease check at its edge, and that currencies are never
// mixed (D-285).
func TestCheckAccountCash(t *testing.T) {
	t.Parallel()
	usd, err := kernel.ParseMoney("8000", currency(t, "USD"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name               string
		others, fief, cash kernel.Money
		ok, over           bool
	}{
		{"exactly the cash", pln(t, "3000"), pln(t, "5000"), pln(t, "8000"), true, false},
		{"a grosz more", pln(t, "3000.01"), pln(t, "5000"), pln(t, "8000"), false, true},
		{"cash of another currency", pln(t, "3000"), pln(t, "5000"), usd, false, false},
		{"fiefs of another currency", usd, pln(t, "5000"), pln(t, "8000"), false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := fiefs.CheckAccountCash(tt.others, tt.fief, tt.cash)
			if (err == nil) != tt.ok || errors.Is(err, fiefs.ErrAccountCash) != tt.over {
				t.Errorf("CheckAccountCash = %v; want fits %t, too much %t", err, tt.ok, tt.over)
			}
		})
	}
}

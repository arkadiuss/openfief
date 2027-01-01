package ui

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestAccountSources checks that each installed connector that can feed an
// account is a choice (D-314), and that market data, exchange rates, views and
// what isn't approved are none.
func TestAccountSources(t *testing.T) {
	t.Parallel()
	connector := func(instance string, institutions ...string) *viewsv1.Plugin {
		return &viewsv1.Plugin{Instance: instance, Capabilities: []string{connectorCapability}, ApprovedInstitutions: institutions}
	}
	prices := connector("prices-main", "eodhd")
	prices.MarketData = true
	both := connector("both-main", "synthetic-broker")
	both.MarketData, both.RequestedMarketData = true, true
	got := accountSources([]*viewsv1.Plugin{
		both,
		connector("xtb-main", "xtb"), connector("bonds-main", bondInstitution), connector("flex-main", "ibkr"), connector("bank-main", "synthetic-bank"),
		connector("nbp-fx", "nbp"), prices, connector("waits-main"),
		{Instance: "ui", Capabilities: []string{"view"}},
	})
	type choice struct{ Value, Name, Button string }
	short := make([]choice, 0, len(got))
	for _, s := range got {
		short = append(short, choice{s.Value, s.Name, s.Button})
	}
	want := []choice{
		{"flex-main/ibkr", "Interactive Brokers", "Create account"},
		{"bonds-main/pl-treasury-bonds", "Polish treasury bonds", "Create account and add its lots"},
		{"bank-main/synthetic-bank", "synthetic-bank", "Create account"},
		{"both-main/synthetic-broker", "synthetic-broker", "Create account"},
		{"xtb-main/xtb", "XTB", "Create account and upload a statement"},
	}
	if diff := cmp.Diff(want, short); diff != "" {
		t.Errorf("sources (-want +got):\n%s", diff)
	}
}

// TestAddAccountStartsFromItsSource checks that the form offers the sources and
// how to get another, and that a chosen one sets the connector and institution
// and leads to the entry its data needs.
func TestAddAccountStartsFromItsSource(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for _, path := range []string{accountsPath, "/setup?step=accounts"} {
		wantBody(t, h.ownersPage(t, path), "Where does its data come from?", `value="ibkr-main/ibkr" required data-button="Create account"`, "Interactive Brokers</span>",
			"Nothing yet</span>", "Fees and other details: optional now, changeable later", "Don't see your institution?", "openfief plugin install &lt;name&gt; --version &lt;version&gt;")
	}
	tests := []struct{ name, body, call, to string }{
		{"bonds", "source=bonds-main/pl-treasury-bonds", "|pl-treasury-bonds|core|bonds-main|", "/accounts/x?tab=lots#bond-lot-title"},
		{"files", "source=xtb-main/xtb", "|xtb|core|xtb-main|", "/accounts/x#upload"},
		{"a sync", "source=ibkr-main/ibkr", "|ibkr|core|ibkr-main|", accountsPath},
		{"nothing yet", "source=none&institution=synthetic-bank", "|synthetic-bank|core||", accountsPath},
		{"nothing yet for bonds", "source=none&institution=pl-treasury-bonds", "|pl-treasury-bonds|core||", accountsPath},
		{"nothing yet for files", "source=none&institution=xtb", "|xtb|core||", accountsPath},
		{"a broker account wins", "source=xtb-main/xtb&broker=ibkr-main/U0000001", "||core|ibkr-main|U0000001", accountsPath},
		{"a broker account whose data comes from files", "source=ibkr-main/ibkr&broker=xtb-main/U0000001", "||core|xtb-main|U0000001", "/accounts/x#upload"},
	}
	for _, tt := range tests {
		wantGoesTo(t, h.serve(t, withSession(form(accountsPath, "name=Mine&sleeve=core&next=/accounts&"+tt.body), ownerSession)), tt.to)
		calls := seen(h.accounts, func() []string { return h.accounts.calls })
		if got := calls[len(calls)-1]; got != "create Mine"+tt.call {
			t.Errorf("%s: the core got %q, want %q", tt.name, got, "create Mine"+tt.call)
		}
	}
	wantNoBody(t, h.serve(t, withSession(request(http.MethodGet, accountsPath, ""), readSession)), "Where does its data come from?", "Don't see your institution?")
	h.read.locked(func() { h.read.pluginsUnavailable = true })
	unknown := h.ownersPage(t, accountsPath)
	wantBody(t, unknown, "only connectors it has seen are listed", `id="new-account-instance"`)
	wantNoBody(t, unknown, "Where does its data come from?")
}

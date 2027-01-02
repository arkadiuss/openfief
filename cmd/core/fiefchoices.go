package main

import (
	"cmp"
	"context"
	"log/slog"
	"maps"
	"slices"

	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/portfolio"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
)

// fiefChoices reads what a new fief can be made of. It decides nothing: the approval checks all of it.
type fiefChoices struct {
	fiefs    *fiefspg.Store
	theses   *thesispg.Store
	agents   installedPlugins
	accounts interface {
		Accounts(ctx context.Context) ([]ledger.Account, error)
	}
	sleeves interface {
		Sleeves(ctx context.Context) ([]portfolio.Sleeve, error)
	}
	cash        *accountsCash
	connections tradingConnections
	log         *slog.Logger
}

// newFiefChoices returns the choices for fiefs that t trades.
func newFiefChoices(d *connectorDeps, t *trading, agents fiefAccess) *fiefChoices {
	db := joined(d.pool)
	return &fiefChoices{
		fiefs: fiefspg.New(db), theses: thesispg.New(db), agents: agents.agents, accounts: d.ledger, sleeves: d.sleeves,
		cash: t.cash, connections: t.connections, log: d.log,
	}
}

// read returns the choices.
func (c *fiefChoices) read(ctx context.Context) (views.FiefChoices, error) {
	out := views.FiefChoices{SuggestedDrawdownLimit: fiefs.SuggestedDrawdownLimit()}
	theses, err := c.theses.List(ctx)
	if err != nil {
		return views.FiefChoices{}, err //nolint:wrapcheck // the store says what it did
	}
	slices.SortStableFunc(theses, func(a, b thesis.Summary) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	for i := range theses {
		out.Theses = append(out.Theses, views.FiefChoiceThesis{ID: theses[i].ID, Statement: theses[i].Draft.Statement})
	}
	if out.Agents, err = c.installedAgents(ctx); err != nil {
		c.log.LogAttrs(ctx, slog.LevelWarn, "a new fief has no agent to choose: it isn't known which are installed", slog.String("error", kernel.LogSafe(err)))
		out.Agents, out.AgentsUnknown = nil, true
	}
	if out.Sleeves, err = c.leasable(ctx); err != nil {
		return views.FiefChoices{}, err
	}
	return out, nil
}

// installedAgents returns the instances of the installed agents, by name, without those that are
// being uninstalled.
func (c *fiefChoices) installedAgents(ctx context.Context) ([]string, error) {
	if c.agents == nil {
		return nil, nil
	}
	records, err := c.agents.InstalledPlugins(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the caller says what it asked for
	}
	var out []string
	for i := range records {
		if r := &records[i]; !r.Deleting && isAgent(r) {
			out = append(out, r.Instance)
		}
	}
	slices.Sort(out)
	return out, nil
}

// isAgent reports whether the plugin is an agent: its grant approves that capability and its running
// version asks for it.
func isAgent(r *views.PluginRecord) bool {
	return slices.Contains(r.Effective, string(plugins.CapabilityAgent))
}

// leasable returns the sleeves a fief can be leased from (GR-6) with their accounts, by name.
func (c *fiefChoices) leasable(ctx context.Context) ([]views.FiefChoiceSleeve, error) {
	sleeves, err := c.sleeves.Sleeves(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	accounts, err := c.accounts.Accounts(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the ledger says what it did
	}
	// An account the owner deleted has no name here, and is offered for nothing (D-120).
	names := make(map[ledger.AccountID]string, len(accounts))
	for i := range accounts {
		names[accounts[i].ID] = accounts[i].Name
	}
	var out []views.FiefChoiceSleeve
	for i := range sleeves {
		if sleeves[i].Role != portfolio.RoleOffensive {
			continue
		}
		of, err := c.on(ctx, fiefsapp.SleeveID(sleeves[i].ID), names)
		if err != nil {
			return nil, err
		}
		out = append(out, views.FiefChoiceSleeve{ID: string(sleeves[i].ID), Name: sleeves[i].Name, Accounts: of})
	}
	slices.SortFunc(out, func(a, b views.FiefChoiceSleeve) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// on returns the accounts of the sleeve.
func (c *fiefChoices) on(ctx context.Context, sleeve fiefsapp.SleeveID, names map[ledger.AccountID]string) ([]views.FiefChoiceAccount, error) {
	of, err := c.cash.accounts.SleeveAccounts(ctx, sleeve)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what it read
	}
	out := make([]views.FiefChoiceAccount, 0, len(of))
	for _, a := range of {
		name, there := names[a.ID]
		if !there {
			continue
		}
		one := views.FiefChoiceAccount{ID: string(a.ID), Name: name, Connected: c.connections.has(a.ID)}
		if one.Free, err = c.free(ctx, sleeve, a.ID); err != nil {
			// The other accounts still have a choice. The core checks each lease anew.
			c.log.LogAttrs(ctx, slog.LevelWarn, "it can't be told what an account has free for a new fief",
				slog.String("account", string(a.ID)), slog.String("error", kernel.LogSafe(err, executionapp.ErrFillsUnconnected)))
			one.Free, one.FreeUnknown = nil, true
		}
		out = append(out, one)
	}
	slices.SortFunc(out, func(a, b views.FiefChoiceAccount) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// free returns the most a new lease on the account can be in each currency it has cash in: the
// lower of what the leases leave of the sleeve's cash and what they leave of the account's. The
// approval checks both again under their locks.
func (c *fiefChoices) free(ctx context.Context, sleeve fiefsapp.SleeveID, account ledger.AccountID) ([]kernel.Money, error) {
	has, err := c.cash.figures.Held(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says what it read
	}
	var out []kernel.Money
	for _, in := range slices.SortedFunc(maps.Keys(has), func(a, b kernel.Currency) int { return cmp.Compare(a.String(), b.String()) }) {
		if has[in].Sign() <= 0 {
			continue
		}
		spending, err := c.fiefs.LeftToSpend(ctx, account, in, "")
		if err != nil {
			return nil, err //nolint:wrapcheck // the store says what it did
		}
		whole, err := c.cash.sleeve.SleeveCash(ctx, sleeve, in)
		if err != nil {
			return nil, err //nolint:wrapcheck // it says what it read
		}
		leased, err := c.fiefs.Leased(ctx, sleeve, in, "")
		if err != nil {
			return nil, err //nolint:wrapcheck // the store says what it did
		}
		left := has[in].Sub(spending.Total.Amount())
		if of := whole.Amount().Sub(leased.Total.Amount()); of.Cmp(left) < 0 {
			left = of
		}
		if left.Sign() > 0 {
			out = append(out, kernel.NewMoney(left, in))
		}
	}
	return out, nil
}

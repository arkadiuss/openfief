package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	attentionpg "github.com/arkadiuss/openfief/internal/attention/postgres"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	identityapp "github.com/arkadiuss/openfief/internal/identity/app"
	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	ingestapp "github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	"github.com/arkadiuss/openfief/internal/portfolio"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app/fiefview"
	"github.com/arkadiuss/openfief/internal/views/connectapi"
)

// fiefValuer tells what a fief is worth now (D-246, D-272), as *fiefsapp.Worth does.
type fiefValuer interface {
	Current(ctx context.Context, r *fiefsapp.Record) (fiefsapp.WorthNow, error)
}

// fiefPages reads the fiefs, their orders and what they name for their pages
// (fiefview), over the stores of the contexts that keep them. It changes
// nothing, and fiefview decides who is given what of it.
type fiefPages struct {
	fiefs   *fiefspg.Store
	intents *executionpg.Store
	theses  interface {
		Get(ctx context.Context, id string) (thesis.Thesis, error)
	}
	accounts interface {
		Accounts(ctx context.Context) ([]ledger.Account, error)
	}
	sleeves interface {
		Sleeves(ctx context.Context) ([]portfolio.Sleeve, error)
	}
	// imports has the transactions that an order placed by hand may be.
	imports interface {
		CurrentTransactions(ctx context.Context, account ledger.AccountID) ([]ledger.Transaction, error)
	}
	// inbox has the attention items, whatever they are about.
	inbox interface {
		Items(ctx context.Context, kind attentiondomain.Kind) ([]attentiondomain.Item, error)
	}
	// values is nil while the core trades nowhere: a page then says that nothing values the
	// fief.
	values fiefValuer
	// connections are the trading connections the core has, none while its trading is off.
	connections tradingConnections
	// agents tell whether a fief's agent is still installed, nil where nobody can say.
	agents *fiefAccess
	// wakes reads the wakes of the fiefs' agents, and names the instruments' display names, nil for none.
	wakes *fiefWakes
	names fiefview.Names
	// accepted tells which of the texts the agents proposed the owner accepted.
	accepted acceptedTheses
	// closes tells which of the instruments a fief may trade have a price today.
	closes ingestapp.StoredCloses
	today  func() kernel.Date
	log    *slog.Logger
}

// tradablePriceDays is how old, in days, the newest close of an instrument may be for a
// fief's page to say that it has a price.
const tradablePriceDays = 30

var (
	_ fiefview.Fiefs  = (*fiefPages)(nil)
	_ fiefview.Orders = (*fiefPages)(nil)
)

// newFiefPages returns the pages of the fiefs over the core's database. They value a
// fief just as the check of its drawdown limit does, which runs with t alone: t is nil while the
// trading is off. agents is nil outside a cluster.
func newFiefPages(d *connectorDeps, t *trading, agents *fiefAccess) *fiefPages {
	db := joined(d.pool)
	out := &fiefPages{
		fiefs: fiefspg.New(db), intents: executionpg.New(db), theses: thesispg.New(db), accounts: d.ledger, sleeves: d.sleeves, imports: d.ledger,
		closes: d.closes, today: d.today, log: d.log, inbox: attentionpg.New(db), agents: agents,
	}
	out.wakes = &fiefWakes{store: orchestrationpg.New(db), pages: out}
	out.accepted = acceptedTheses{store: thesispg.New(db)}
	if d.names != nil {
		out.names = d.names
	}
	if t != nil {
		out.values, out.connections, out.wakes.agents = t.worth, t.connections, t.wakes
	}
	return out
}

// withFiefService returns h with the FiefService mounted next to it, for the
// owner's session, those of readers as authz says (D-297), and the plugins browser
// accepts, which serve browsers. It is on the plugin port and not on the read API,
// so no script token, MCP client or Ask box reaches it. Nothing may store its
// responses.
func withFiefService(h http.Handler, pages *fiefPages, auth *identityapp.Auth, origins identity.Origins, authz identityapp.Authorizer, browser identityconnect.Callers, log *slog.Logger) http.Handler {
	owners := &ownerSessions{auth: auth, origins: origins, noSession: fiefview.ErrNoSession, notOwner: fiefview.ErrNotOwner}
	uses := fiefview.New(owners, pages, pages).WithReaders(fiefReaders{auth: auth, origins: origins}, identityapp.FiefRights(authz)).
		WithWakes(pages.wakes, fiefTrades{pages: pages}, pages.names, pages.accepted)
	path, handler := connectapi.NewFiefs(uses, identityconnect.NewCallerInterceptor(browser, log), log)
	mux := http.NewServeMux()
	mux.Handle(path, noStore(handler))
	mux.Handle("/", h)
	return mux
}

// Any says whether there is a fief.
func (p *fiefPages) Any(ctx context.Context) (bool, error) {
	return p.fiefs.Any(ctx) //nolint:wrapcheck // the store says what it did
}

// List returns at most limit fiefs after the fief after.
func (p *fiefPages) List(ctx context.Context, after string, limit int) ([]views.Fief, error) {
	listed, err := p.listed(ctx, after, limit)
	if err != nil {
		return nil, err
	}
	return p.read(ctx, listed)
}

// IDs returns the IDs of at most limit fiefs after the fief after.
func (p *fiefPages) IDs(ctx context.Context, after string, limit int) ([]string, error) {
	listed, err := p.listed(ctx, after, limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(listed))
	for _, l := range listed {
		out = append(out, string(l.ID))
	}
	return out, nil
}

// These returns the fiefs ids, without those there aren't.
func (p *fiefPages) These(ctx context.Context, ids []string) ([]views.Fief, error) {
	listed := make([]fiefsapp.Listed, 0, len(ids))
	for _, id := range ids {
		l, err := p.fiefs.Listed(ctx, fiefs.ID(id))
		if errors.Is(err, fiefsapp.ErrUnknownFief) {
			continue
		}
		if err != nil {
			return nil, err //nolint:wrapcheck // the store says what it did
		}
		listed = append(listed, l)
	}
	return p.read(ctx, listed)
}

// FirstApproval returns when the owner first approved the fief, the zero time for never.
func (p *fiefPages) FirstApproval(ctx context.Context, id string) (time.Time, error) {
	return p.fiefs.FirstApprovedAt(ctx, fiefs.ID(id)) //nolint:wrapcheck // the store says what it did
}

// Fief returns the fief id.
func (p *fiefPages) Fief(ctx context.Context, id string) (views.Fief, error) {
	listed, err := p.fiefs.Listed(ctx, fiefs.ID(id))
	if errors.Is(err, fiefsapp.ErrUnknownFief) {
		return views.Fief{}, fiefview.ErrUnknownFief
	}
	if err != nil {
		return views.Fief{}, err //nolint:wrapcheck // the store says what it did
	}
	around, err := p.around(ctx)
	if err != nil {
		return views.Fief{}, err
	}
	out, err := p.readFief(ctx, listed, around)
	if err != nil || out.Unreadable {
		return out, err
	}
	out.Connected = p.connections.has(out.Account)
	if out.Over() {
		return out, nil
	}
	if failed := p.withRules(ctx, listed.ID, &out); failed != nil {
		return views.Fief{}, failed
	}
	if failed := p.withAgent(ctx, listed.ID, &out); failed != nil {
		return views.Fief{}, failed
	}
	if failed := p.withOwnSales(ctx, &out); failed != nil {
		return views.Fief{}, failed
	}
	out.OpenOrders = p.openOrders(ctx, listed.ID)
	return out, nil
}

// fiefSurroundings are what the pages show around the fiefs: the names of their
// accounts and sleeves, and the kills that stand.
type fiefSurroundings struct {
	accounts map[ledger.AccountID]string
	sleeves  map[string]string
	kills    []views.FiefKill
}

// fiefView returns what the views show of r alone.
func fiefView(r *fiefsapp.Record) views.Fief {
	f, u := &r.Fief, r.Fief.Budget.Usage()
	budget := f.Budget.Record()
	out := views.Fief{
		ID: string(f.ID), State: string(f.State), Agent: string(r.Agent), Sleeve: string(r.Sleeve), Account: f.Account,
		Mode: string(f.Mode), Lease: budget.Lease, Gains: string(budget.Gains),
		Usage: views.FiefUsage{
			Reserved: u.Reserved, Cost: u.Cost, ExitReserve: u.ExitReserve, Shortfall: u.Shortfall, Total: f.Budget.Used(), Left: f.Budget.Available(),
		},
		Suspension: string(f.Suspension), Voided: string(f.Voided), HandedOverAt: f.HandedOverAt,
	}
	if ceiling, ok := f.Budget.Ceiling(); ok {
		out.Ceiling = &ceiling
	}
	if !f.DrawdownLimit.IsZero() {
		out.DrawdownLimit = &f.DrawdownLimit
	}
	out.ExitLacks = exitLacks(&f.Budget)
	for i := range budget.Holdings {
		h := &budget.Holdings[i]
		out.Holdings = append(out.Holdings, views.FiefHolding{Instrument: h.Instrument, Quantity: h.Units, Cost: costOf(r.Lots, h.Instrument, budget.Lease.Currency()), ExitReserve: h.Exit})
	}
	for i := range budget.Reservations {
		s := &budget.Reservations[i]
		out.Reservations = append(out.Reservations, views.FiefReservation{ID: string(s.ID), Sale: s.Sale, Instrument: s.Instrument, Quantity: s.Units, Limit: s.Limit, Held: s.Uses()})
	}
	return out
}

// exitLacks is what the exit-fee reserves of all the holdings of b lack, nil for nothing.
func exitLacks(b *fiefs.Budget) *kernel.Money {
	var lacks kernel.Decimal
	for _, s := range b.ExitShortfalls() {
		lacks = lacks.Add(s.Lacks.Amount())
	}
	if lacks.IsZero() {
		return nil
	}
	all := kernel.NewMoney(lacks, b.Lease().Currency())
	return &all
}

// costOf is what the lots of an instrument cost. The store read them in the
// currency c.
func costOf(lots []ledger.Lot, in ledger.Instrument, c kernel.Currency) kernel.Money {
	var cost kernel.Decimal
	for i := range lots {
		if lots[i].Instrument == in {
			cost = cost.Add(lots[i].Cost.Amount())
		}
	}
	return kernel.NewMoney(cost, c)
}

// History returns at most limit entries of the fief's history before the cursor.
func (p *fiefPages) History(ctx context.Context, id string, before *views.FiefHistoryCursor, limit int) ([]fiefview.Entry, error) {
	var from *fiefsapp.HistoryCursor
	if before != nil {
		from = &fiefsapp.HistoryCursor{At: before.At, Kind: fiefsapp.HistoryKind(before.Kind), Seq: before.Seq}
	}
	got, err := p.fiefs.History(ctx, fiefs.ID(id), from, limit)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	out := make([]fiefview.Entry, 0, len(got))
	for i := range got {
		c := got[i].Cursor()
		out = append(out, fiefview.Entry{FiefHistoryEntry: historyView(&got[i]), Cursor: views.FiefHistoryCursor{At: c.At, Kind: string(c.Kind), Seq: c.Seq}})
	}
	return out, nil
}

func historyView(e *fiefsapp.HistoryEntry) views.FiefHistoryEntry {
	out := views.FiefHistoryEntry{At: e.At}
	switch e.Kind {
	case fiefsapp.HistoryTransition:
		out.Transition = &views.FiefTransition{From: string(e.From), To: string(e.To), Suspension: string(e.Suspension), Voided: string(e.Voided)}
	case fiefsapp.HistoryBreach:
		out.Breach = &views.FiefBreach{Kind: string(e.Breach), Fill: string(e.Fill)}
	case fiefsapp.HistoryUpgrade:
		out.Upgrade = &views.FiefAgentUpgrade{From: e.ImageBefore, To: e.Image}
	case fiefsapp.HistoryDecision:
		out.Terms = &views.FiefTerms{Event: string(e.Event), Unreadable: e.Decision == nil}
		if d := e.Decision; d != nil {
			out.Terms.Approved, out.Terms.Mode, out.Terms.Gains = d.Approved, string(d.Mode), string(d.Gains)
			out.Terms.Lease, out.Terms.Ceiling, out.Terms.DrawdownLimit = d.Lease, d.Ceiling, d.DrawdownLimit
		}
	}
	return out
}

// Orders returns at most limit of the fief's orders after the one named after.
func (p *fiefPages) Orders(ctx context.Context, fief string, awaiting bool, after string, limit int) ([]views.FiefOrder, error) {
	listed, err := p.intents.List(ctx, fiefs.ID(fief), awaiting, execution.IntentID(after), limit)
	if errors.Is(err, executionapp.ErrUnknownIntent) {
		return nil, fmt.Errorf("%w: no such order", views.ErrInvalidCursor)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	return p.ordersOf(ctx, fiefs.ID(fief), listed)
}

// OrderOf returns the ID of the fief's order that views.FiefOrderAlias names alias.
func (p *fiefPages) OrderOf(ctx context.Context, fief, alias string) (string, error) {
	sum, err := hex.DecodeString(alias)
	if err != nil {
		return "", fmt.Errorf("%w: no such order", views.ErrInvalidCursor)
	}
	id, err := p.intents.Hashed(ctx, fiefs.ID(fief), sum)
	if errors.Is(err, executionapp.ErrUnknownIntent) {
		return "", fmt.Errorf("%w: no such order", views.ErrInvalidCursor)
	}
	if err != nil {
		return "", err //nolint:wrapcheck // the store says what it did
	}
	return string(id), nil
}

// ordersOf reads the orders of the fief's listed intents.
func (p *fiefPages) ordersOf(ctx context.Context, fief fiefs.ID, listed []executionapp.ListedIntent) ([]views.FiefOrder, error) {
	ended, err := p.ends(ctx, fief)
	if err != nil {
		return nil, err
	}
	out := make([]views.FiefOrder, 0, len(listed))
	for _, l := range listed {
		o, err := p.order(ctx, l.ID)
		if err != nil {
			return nil, err
		}
		if o.Unreadable {
			o.Status = string(l.State)
		}
		o.SubmittedAt, o.Unaccounted, o.SettledAt = l.SubmittedAt, string(ended.unaccounted[l.ID]), ended.settled[l.ID]
		out = append(out, o)
	}
	return out, nil
}

func (p *fiefPages) listed(ctx context.Context, after string, limit int) ([]fiefsapp.Listed, error) {
	listed, err := p.fiefs.List(ctx, fiefs.ID(after), limit)
	if errors.Is(err, fiefsapp.ErrUnknownFief) {
		return nil, fmt.Errorf("%w: no such fief", views.ErrInvalidCursor)
	}
	return listed, err //nolint:wrapcheck // the store says what it did
}

// read reads each of the fiefs listed.
func (p *fiefPages) read(ctx context.Context, listed []fiefsapp.Listed) ([]views.Fief, error) {
	if len(listed) == 0 {
		return nil, nil
	}
	around, err := p.around(ctx)
	if err != nil {
		return nil, err
	}
	out, once := make([]views.Fief, 0, len(listed)), readingClosesOnce(ctx)
	for _, l := range listed {
		f, err := p.readFief(once, l, around)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// openOrders counts the open orders of the fief's agent that stay as they are, nil when they can't be
// told: the fief's page is there without that too. The cancels are read after the orders, so one
// asked for in between leaves its order out.
func (p *fiefPages) openOrders(ctx context.Context, id fiefs.ID) *int {
	open, err := p.intents.OpenOrders(ctx, id)
	var ending []execution.IntentID
	if err == nil && len(open.Cancel) > 0 {
		ending, err = p.intents.ToBeCancelled(ctx, id)
	}
	if err != nil {
		p.log.LogAttrs(ctx, slog.LevelWarn, "a fief's page can't say how many of its orders are open", slog.String("error", kernel.LogSafe(err)))
		return nil
	}
	if len(open.NotListed) > 0 {
		return nil
	}
	n := 0
	for i := range open.Cancel {
		if !slices.Contains(ending, open.Cancel[i].Intent) {
			n++
		}
	}
	return &n
}

// withOwnSales says which of the reservations of f are of sales the owner ordered (D-271).
func (p *fiefPages) withOwnSales(ctx context.Context, f *views.Fief) error {
	for i := range f.Reservations {
		r := &f.Reservations[i]
		if !r.Sale {
			continue
		}
		placed, err := p.intents.Intent(ctx, execution.IntentID(r.ID))
		if err != nil && !errors.Is(err, executionapp.ErrUnknownIntent) {
			return err //nolint:wrapcheck // the store says what it did
		}
		r.Owners = placed.Intent.Origin == execution.OriginSellAll
	}
	return nil
}

// withAgent adds to out what the agent of the fief id was seen to run last, and whether the install
// that ran it is still there.
func (p *fiefPages) withAgent(ctx context.Context, id fiefs.ID, out *views.Fief) error {
	of, err := p.fiefs.AccessOf(ctx, id)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it did
	}
	if !of.Leased() || of.Runs.Image == "" {
		return nil
	}
	out.AgentImage, out.AgentImageSince = of.Runs.Image, of.Runs.At
	if p.agents == nil {
		return nil
	}
	now, err := p.agents.AgentInstall(ctx, of.Agent)
	if err != nil {
		p.log.LogAttrs(ctx, slog.LevelWarn, "a fief's page can't say whether its agent is installed", slog.String("error", kernel.LogSafe(err)))
		return nil
	}
	there := now.UID == of.AgentUID
	out.AgentInstalled = &there
	return nil
}

// order reads the intent id with its order, or returns it as unreadable when its rows make none.
func (p *fiefPages) order(ctx context.Context, id execution.IntentID) (views.FiefOrder, error) {
	placed, err := p.intents.Intent(ctx, id)
	if errors.Is(err, executionapp.ErrCorrupt) {
		p.log.LogAttrs(ctx, slog.LevelError, "an intent's record can't be read", slog.String("error", kernel.LogSafe(err, executionapp.ErrCorrupt)))
		return views.FiefOrder{ID: string(id), Unreadable: true}, nil
	}
	if err != nil {
		return views.FiefOrder{}, err //nolint:wrapcheck // the store says what it did
	}
	return orderView(&placed), nil
}

// withRules gives out the rules of the fief id that hold, and the instruments it may trade by them. A
// rule set that can't be read gives none: its fief still shows.
func (p *fiefPages) withRules(ctx context.Context, id fiefs.ID, out *views.Fief) error {
	set, err := p.fiefs.RuleSet(ctx, id)
	switch {
	case errors.Is(err, fiefsapp.ErrNoRuleSet) || (err == nil && set.Voided):
		return nil
	case errors.Is(err, fiefsapp.ErrCorrupt):
		p.log.LogAttrs(ctx, slog.LevelError, "a fief's rule set can't be read", slog.String("error", kernel.LogSafe(err, fiefsapp.ErrCorrupt)))
		return nil
	case err != nil:
		return err //nolint:wrapcheck // the store says what it did
	}
	out.Rules, out.RulesVersion = rulesView(&set.Rules), set.Version
	out.Tradable, err = p.tradable(ctx, out.Rules.Instruments)
	return err
}

// tradable says of each of the instruments whether it has a price.
func (p *fiefPages) tradable(ctx context.Context, instruments []ledger.Instrument) ([]views.FiefTradable, error) {
	today := p.today()
	out := make([]views.FiefTradable, 0, len(instruments))
	for _, in := range instruments {
		priced, err := p.closes.HasCloseBetween(ctx, in, today.AddDays(-tradablePriceDays), today)
		if err != nil {
			return nil, fmt.Errorf("looking for the price of what a fief may trade: %w", err)
		}
		out = append(out, views.FiefTradable{Instrument: in, Priced: priced})
	}
	return out, nil
}

func (p *fiefPages) around(ctx context.Context) (*fiefSurroundings, error) {
	accounts, err := p.accounts.Accounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("naming the accounts: %w", err)
	}
	sleeves, err := p.sleeves.Sleeves(ctx)
	if err != nil {
		return nil, fmt.Errorf("naming the sleeves: %w", err)
	}
	kills, err := p.fiefs.StandingKills(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the store says what it did
	}
	out := &fiefSurroundings{accounts: map[ledger.AccountID]string{}, sleeves: map[string]string{}}
	for i := range accounts {
		out.accounts[accounts[i].ID] = accounts[i].Name
	}
	for i := range sleeves {
		out.sleeves[string(sleeves[i].ID)] = sleeves[i].Name
	}
	for _, k := range kills {
		out.kills = append(out.kills, views.FiefKill{Sleeve: string(k.Scope.Sleeve), Agent: string(k.Scope.Agent), At: k.At, Unfinished: !k.Finished})
	}
	return out, nil
}

// readFief reads the fief l whole, or returns it as unreadable when its rows make no
// fief.
func (p *fiefPages) readFief(ctx context.Context, l fiefsapp.Listed, around *fiefSurroundings) (views.Fief, error) {
	r, err := p.fiefs.Read(ctx, l.ID)
	if errors.Is(err, fiefsapp.ErrCorrupt) {
		p.log.LogAttrs(ctx, slog.LevelError, "a fief's record can't be read", slog.String("error", kernel.LogSafe(err, fiefsapp.ErrCorrupt)))
		return unreadableFief(&l, around), nil
	}
	if err != nil {
		return views.Fief{}, err //nolint:wrapcheck // the store says what it did
	}
	out := fiefView(&r)
	if r.Fief.State == l.State {
		out.Since = l.Since // it hasn't moved on since it was listed
	}
	out.AccountName, out.SleeveName = around.accounts[out.Account], around.sleeves[out.Sleeve]
	if !out.Over() { // a kill has nothing left to hold of one that is
		for _, k := range around.kills {
			if k.Reaches(out.Agent, out.Sleeve) {
				out.Kills = append(out.Kills, k)
			}
		}
	}
	out.Thesis = views.NewFiefThesis(r.Thesis, p.thesis(ctx, r.Thesis, r.ThesisVersion), r.ThesisVersion.Number)
	p.value(ctx, &r, &out)
	return out, nil
}

// logUnread logs, by its class alone, why a fief's record couldn't be read.
func (p *fiefPages) logUnread(ctx context.Context, err error) {
	p.log.LogAttrs(ctx, slog.LevelWarn, "a fief's record can't be read for a review", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded, fiefsapp.ErrCorrupt)))
}

// disputedView returns the newest of the disputed closes, as many as a page shows.
func disputedView(closes []fiefsapp.DisputedClose) []views.FiefDisputedPrice {
	if len(closes) == 0 {
		return nil
	}
	shown, _ := views.CutFiefWaiting(closes)
	out := make([]views.FiefDisputedPrice, 0, len(shown))
	for _, d := range shown {
		out = append(out, views.FiefDisputedPrice{Instrument: d.Instrument, Day: d.Day})
	}
	return out
}

// unreadableFief is what is known of the fief l whose rows make no fief. A kill of an agent or a
// sleeve may be over it: nobody can tell which its own are.
func unreadableFief(l *fiefsapp.Listed, around *fiefSurroundings) views.Fief {
	out := views.Fief{ID: string(l.ID), State: string(l.State), Since: l.Since, Unreadable: true}
	if out.Over() {
		return out
	}
	for _, k := range around.kills {
		k.Uncertain = !k.Reaches("", "")
		out.Kills = append(out.Kills, k)
	}
	return out
}

// thesis returns the versions of the thesis id, or none when it can't be read:
// the page then says so, and the fief still shows. So it does when the text of the version
// approved isn't the one the owner signed (D-244), since none of its versions can be trusted.
func (p *fiefPages) thesis(ctx context.Context, id string, approved fiefs.ThesisVersion) []views.FiefThesisVersion {
	t, err := p.theses.Get(ctx, id)
	if err != nil {
		p.log.LogAttrs(ctx, slog.LevelWarn, "a fief's thesis can't be read", slog.String("error", kernel.LogSafe(err, thesis.ErrNotFound)))
		return nil
	}
	out := make([]views.FiefThesisVersion, 0, len(t.Versions))
	for i := range t.Versions {
		v := &t.Versions[i]
		if v.Number == approved.Number && v.Draft.SHA256() != approved.SHA256 {
			p.log.LogAttrs(ctx, slog.LevelError, "a fief's thesis isn't the text the owner approved")
			return nil
		}
		out = append(out, views.FiefThesisVersion{
			Version: v.Number, Statement: v.Draft.Statement, Horizon: string(v.Draft.Horizon),
			Instruments: v.Draft.Instruments, Invalidation: v.Draft.Invalidation, Sources: v.Draft.Sources,
		})
	}
	return out
}

// value adds what an open fief is worth to out, or why nothing says so.
func (p *fiefPages) value(ctx context.Context, r *fiefsapp.Record, out *views.Fief) {
	if r.Fief.State != fiefs.StateActive && r.Fief.State != fiefs.StateSuspended {
		return
	}
	if p.values == nil {
		out.Unvalued = &views.FiefValueUnknown{Why: views.FiefNotValued}
		return
	}
	now, err := p.values.Current(ctx, r)
	out.Disputed = disputedView(now.Disputed)
	if err == nil && now.Unknown != nil {
		out.Unvalued = &views.FiefValueUnknown{Why: string(now.Unknown.Why), Instrument: now.Unknown.Instrument}
		return
	}
	var strict, latest *views.FiefValue
	if err == nil {
		strict, err = valueView(now.Strict)
	}
	if err == nil {
		latest, err = valueView(now.Latest)
	}
	if err != nil || latest == nil {
		p.log.LogAttrs(ctx, slog.LevelWarn, "a fief can't be valued for its page", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		out.Unvalued = &views.FiefValueUnknown{Why: views.FiefValueFailed}
		return
	}
	out.Value, out.Latest = strict, &views.FiefLatestValue{FiefValue: *latest, Oldest: now.Oldest}
}

// valueView returns what the views show of v, nil for none.
func valueView(v *fiefs.Valuation) (*views.FiefValue, error) {
	if v == nil {
		return nil, nil //nolint:nilnil // a fief may have no such value, which is no failure
	}
	fall, err := v.FallPercent()
	if err != nil {
		return nil, fmt.Errorf("measuring the fall: %w", err)
	}
	return &views.FiefValue{Value: v.Value, Peak: v.Peak, Fall: fall}, nil
}

func orderView(p *executionapp.Placed) views.FiefOrder {
	i := &p.Intent
	out := views.FiefOrder{
		ID: string(i.ID), Status: string(i.State), Owners: i.Origin == execution.OriginSellAll, ByHand: i.Route == execution.RouteByHand,
		Sale: i.Side == execution.SideSell, Instrument: i.Instrument, Quantity: i.Quantity, Limit: i.Limit,
		ThesisVersion: i.ThesisVersion, ExpiresAt: p.ExpiresAt, Decision: decisionView(&i.Decision), Wake: p.Wake,
	}
	if i.RoutingDecision.Outcome != "" {
		d := decisionView(&i.RoutingDecision)
		out.Routing = &d
	}
	if o := p.Order; o != nil {
		out.Status = string(o.State)
		for k := range o.Fills {
			f := &o.Fills[k]
			out.Fills = append(out.Fills, views.FiefFill{ID: string(f.ID), Quantity: f.Quantity, Price: f.Price, Fee: f.Fee, At: f.At})
		}
	}
	return out
}

func decisionView(d *execution.PolicyDecision) views.FiefDecision {
	out := views.FiefDecision{Allowed: d.Outcome == execution.OutcomeAllow, Version: d.PolicyVersion}
	for _, id := range d.Rules {
		out.Rules = append(out.Rules, string(id))
	}
	if q := &d.BandQuote; !q.Price.IsZero() {
		out.Quote = &views.FiefQuote{Price: q.Price, Basis: string(q.Basis), Age: q.AgeTradingDays}
	}
	return out
}

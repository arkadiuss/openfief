package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// errUnpaired reports a row whose instruments aren't an ISIN and a symbol each.
var errUnpaired = errors.New("an instrument has no ISIN or no symbol")

// standing says of the fief of the rule set r whether an approval that gave it a rule set
// stands: the last approval of the fief, or one of a rule set after it. Each later rule
// set is a change of that one, which only an active or suspended fief has. A fief
// approved afresh after its approval was voided has none until it is given one again.
const standing = `EXISTS (
			SELECT FROM fiefs.rule_set g JOIN fiefs.decision d ON d.approval_ref = g.approval_ref AND d.fief_id = g.fief_id
			WHERE g.fief_id = r.fief_id AND g.approval_ref <> '' AND NOT EXISTS (
				SELECT FROM fiefs.decision x WHERE x.fief_id = d.fief_id AND x.event = 'approve' AND x.decision_id > d.decision_id))`

// ruleSetRow is a rule set as its row holds it.
type ruleSetRow struct {
	version                         int
	isins, symbols, sides           []string
	currency, notional, band, least string
	expires, setAt                  time.Time
	intents, window                 int64
	approval                        string
	// lease is the currency of the fief's lease.
	lease string
	// voided says that no approval that gave the fief a rule set stands (standing).
	voided bool
}

// RuleSet returns the fief's latest rule set.
func (s *Store) RuleSet(ctx context.Context, fief fiefs.ID) (app.StoredRuleSet, error) {
	var r ruleSetRow
	err := s.db.QueryRow(ctx, `
		SELECT r.version, r.isins, r.symbols, r.sides, r.currency, r.max_notional::text, r.expires_at, r.band_percent::text, r.max_intents,
			r.window_seconds, r.min_turnover::text, r.approval_ref, r.set_at, f.currency, NOT `+standing+`
		FROM fiefs.rule_set r JOIN fiefs.fief f USING (fief_id) WHERE r.fief_id = $1 ORDER BY r.version DESC LIMIT 1`, string(fief)).Scan(
		&r.version, &r.isins, &r.symbols, &r.sides, &r.currency, &r.notional, &r.expires, &r.band, &r.intents,
		&r.window, &r.least, &r.approval, &r.setAt, &r.lease, &r.voided)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.StoredRuleSet{}, app.ErrNoRuleSet
	}
	if err != nil {
		return app.StoredRuleSet{}, fmt.Errorf("reading the rule set: %w", asCorrupt(err))
	}
	rules, err := r.rules()
	if err != nil {
		return app.StoredRuleSet{}, fmt.Errorf("%w: the rule set: %w", app.ErrCorrupt, err)
	}
	return app.StoredRuleSet{Rules: rules, Version: r.version, Approval: fiefs.Approval(r.approval), SetAt: r.setAt.UTC(), Voided: r.voided}, nil
}

// rules decodes the row, which has to make a rule set the domain takes.
func (r *ruleSetRow) rules() (fiefs.RuleSet, error) {
	d := &decoder{}
	d.currency = decode(d, r.currency, kernel.ParseCurrency)
	lease := decode(d, r.lease, kernel.ParseCurrency)
	spec := &fiefs.RuleSpec{
		MaxNotional: d.money(r.notional), Expires: r.expires, BandPercent: decode(d, r.band, kernel.ParseDecimal), MinTurnover: d.money(r.least),
	}
	if len(r.isins) != len(r.symbols) {
		return fiefs.RuleSet{}, errUnpaired
	}
	for i, code := range r.isins {
		spec.Instruments = append(spec.Instruments, ledger.Instrument{ISIN: decode(d, code, ledger.ParseISIN), Symbol: r.symbols[i]})
	}
	for _, side := range r.sides {
		spec.Sides = append(spec.Sides, fiefs.Side(side))
	}
	if d.err != nil {
		return fiefs.RuleSet{}, d.err
	}
	// Either one out of range is left zero, which no rule set takes.
	if r.intents <= math.MaxInt {
		spec.MaxIntents = int(r.intents)
	}
	if r.window <= int64(math.MaxInt64/time.Second) {
		spec.Window = time.Duration(r.window) * time.Second
	}
	return fiefs.NewRuleSet(spec, lease) //nolint:wrapcheck // the caller says what it is
}

// TradableInstruments returns the instruments on the latest rule set of each fief that is
// approved, active or suspended, each once, in ISIN then symbol order. A rule set whose
// approval no longer stands gives none.
func (s *Store) TradableInstruments(ctx context.Context) ([]ledger.Instrument, error) {
	rows, err := s.db.Query(ctx, `
		SELECT DISTINCT i.isin, i.symbol
		FROM fiefs.rule_set r JOIN fiefs.fief f ON f.fief_id = r.fief_id, unnest(r.isins, r.symbols) AS i (isin, symbol)
		WHERE f.state IN ('approved', 'active', 'suspended') AND `+standing+`
			AND r.version = (SELECT max(version) FROM fiefs.rule_set l WHERE l.fief_id = r.fief_id)
		ORDER BY i.isin, i.symbol`)
	if err != nil {
		return nil, fmt.Errorf("reading what fiefs may trade: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanTradable)
	if err != nil {
		return nil, fmt.Errorf("reading what fiefs may trade: %w", err)
	}
	return out, nil
}

// RuleSetVersion returns the version of the fief's latest rule set.
func (s *Store) RuleSetVersion(ctx context.Context, fief fiefs.ID) (int, error) {
	var version *int
	if err := s.db.QueryRow(ctx, "SELECT max(version) FROM fiefs.rule_set WHERE fief_id = $1", string(fief)).Scan(&version); err != nil {
		return 0, fmt.Errorf("reading the rule set's version: %w", err)
	}
	if version == nil {
		return 0, app.ErrNoRuleSet
	}
	return *version, nil
}

// AddRuleSet stores the fief's next rule set.
func (s *Store) AddRuleSet(ctx context.Context, fief fiefs.ID, r *app.StoredRuleSet) error {
	spec := r.Rules.Spec()
	n, err := nums(spec.MaxNotional.Amount(), spec.BandPercent, spec.MinTurnover.Amount())
	if err != nil {
		return err
	}
	isins, symbols, sides := make([]string, 0, len(spec.Instruments)), make([]string, 0, len(spec.Instruments)), make([]string, 0, len(spec.Sides))
	for _, i := range spec.Instruments {
		isins, symbols = append(isins, i.ISIN.String()), append(symbols, i.Symbol)
	}
	for _, side := range spec.Sides {
		sides = append(sides, string(side))
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO fiefs.rule_set (fief_id, version, isins, symbols, sides, currency, max_notional, expires_at, band_percent, max_intents,
			window_seconds, min_turnover, approval_ref, set_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		string(fief), r.Version, isins, symbols, sides, r.Rules.Currency().String(), n[0], spec.Expires, n[1], spec.MaxIntents,
		int64(spec.Window/time.Second), n[2], string(r.Approval), r.SetAt)
	switch {
	case violates(err, "rule_set_pkey"):
		return app.ErrStale
	case err != nil:
		return fmt.Errorf("storing the rule set: %w", asCorrupt(err))
	}
	return nil
}

func scanTradable(row pgx.CollectableRow) (ledger.Instrument, error) {
	var isin, symbol string
	if err := row.Scan(&isin, &symbol); err != nil {
		return ledger.Instrument{}, fmt.Errorf("scanning an instrument: %w", err)
	}
	parsed, err := ledger.ParseISIN(isin)
	if err != nil {
		return ledger.Instrument{}, fmt.Errorf("%w: an instrument of a rule set: %w", app.ErrCorrupt, err)
	}
	return ledger.Instrument{ISIN: parsed, Symbol: symbol}, nil
}

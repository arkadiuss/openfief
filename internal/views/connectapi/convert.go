package connectapi

import (
	"fmt"
	"math"
	"strings"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/jurisdiction"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
	"github.com/arkadiuss/openfief/internal/portfolio"
	"github.com/arkadiuss/openfief/internal/valuation"
	valuationapp "github.com/arkadiuss/openfief/internal/valuation/app"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// enumNumber returns a domain enum constant's number as a protobuf enum
// number. The domain enums and the protobuf enums share their order, so the
// numbers name the same values (TestEnumsMatch checks every one); a number
// out of range gives the unspecified value, 0.
func enumNumber(d int) int32 {
	if d < 0 || d > math.MaxInt32 {
		return 0
	}
	return int32(d)
}

// parseDate reads a request's YYYY-MM-DD date.
func parseDate(s string) (kernel.Date, error) {
	d, err := kernel.ParseDate(s)
	if err != nil {
		return kernel.Date{}, fmt.Errorf("%w: date: %w", errBadParameter, err)
	}
	return d, nil
}

// pbDate writes a date as YYYY-MM-DD, or "" for the zero date.
func pbDate(d kernel.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.String()
}

// pbMoney converts money, keeping its currency and exact amount.
func pbMoney(m kernel.Money) *viewsv1.Money {
	return &viewsv1.Money{Amount: m.Amount().String(), Currency: m.Currency().String()}
}

// pbMonies converts each of ms.
func pbMonies(ms []kernel.Money) []*viewsv1.Money {
	out := make([]*viewsv1.Money, 0, len(ms))
	for _, m := range ms {
		out = append(out, pbMoney(m))
	}
	return out
}

// pbInstrument converts an instrument.
func pbInstrument(in ledger.Instrument) *viewsv1.Instrument {
	return &viewsv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}
}

// pbSleeve converts a sleeve.
func pbSleeve(s *portfolio.Sleeve) *viewsv1.Sleeve {
	return &viewsv1.Sleeve{
		Id: string(s.ID), Name: s.Name, Kind: string(s.Kind), Role: viewsv1.SleeveRole(enumNumber(int(s.Role))), RoleOverride: s.RoleOverride,
	}
}

// pbAccount converts an account with its tax wrapper and fee rule, its
// sleeve, its payout setting (D-135) and its mark of being opened on its
// seeding day (D-168).
func pbAccount(a *ledger.Account, terms *app.AccountTerms, settings *app.AccountSettings) *viewsv1.Account {
	out := &viewsv1.Account{
		Id: string(a.ID), Institution: a.Institution, Name: a.Name, Sleeve: string(settings.Sleeve),
		TaxWrapper: string(terms.Wrapper), BondPayout: pbPayout(settings.Payout.Payout),
		OpenedOnSeedingDay: a.OpenedOnSeedingDay,
	}
	if since := settings.Payout.Since; !since.IsZero() {
		out.BondPayoutSince = since.String()
	}
	if terms.Fee != nil {
		out.FeeRule = pbFeeRule(terms.Fee)
	}
	out.AccountForm = string(terms.Form)
	if terms.EarlierPayments != nil {
		out.EarlierPayments = pbMoney(*terms.EarlierPayments)
	}
	return out
}

// pbPayout converts a payout setting.
func pbPayout(p ingest.Payout) viewsv1.BondPayout {
	switch p {
	case ingest.PayoutCash:
		return viewsv1.BondPayout_BOND_PAYOUT_CASH
	case ingest.PayoutPaidOut:
		return viewsv1.BondPayout_BOND_PAYOUT_PAID_OUT
	}
	return viewsv1.BondPayout_BOND_PAYOUT_UNSPECIFIED
}

// pbFeeRule converts a fee rule; a zero minimum is unset.
func pbFeeRule(r *jurisdiction.FeeRule) *viewsv1.FeeRule {
	out := &viewsv1.FeeRule{Rate: r.Rate.String(), ConversionRate: r.ConversionRate.String()}
	if !r.Minimum.IsZero() {
		out.Minimum = pbMoney(r.Minimum)
	}
	return out
}

// pbBook converts a ledger account: a holding names its instrument, any other
// kind its currency.
func pbBook(b ledger.Book) *viewsv1.Book {
	out := &viewsv1.Book{Kind: viewsv1.BookKind(enumNumber(int(b.Kind)))}
	if b.Kind == ledger.BookHolding {
		out.Instrument = pbInstrument(b.Instrument)
		return out
	}
	out.Currency = b.Currency.String()
	return out
}

// pbTransaction converts a transaction with its postings and its origin:
// the connector instance that brought it in, and whether that instance is
// removed (D-58).
func pbTransaction(t *ledger.Transaction, origin views.Origin) *viewsv1.Transaction {
	out := &viewsv1.Transaction{
		Source: t.Key.Source, ExternalId: t.Key.ExternalID, Kind: viewsv1.TransactionKind(enumNumber(int(t.Kind))),
		Date: pbDate(t.Date), LotOpened: pbDate(t.LotOpened), Description: t.Description,
		Postings:          make([]*viewsv1.Posting, 0, len(t.Postings)),
		ConnectorInstance: origin.Instance, ConnectorInstanceRemoved: origin.Removed, AccountId: string(t.Account),
	}
	for i := range t.Postings {
		p := &t.Postings[i]
		pp := &viewsv1.Posting{Book: pbBook(p.Book), Amount: pbMoney(p.Amount)}
		if p.Book.Kind == ledger.BookHolding {
			pp.Quantity = p.Quantity.String()
		}
		out.Postings = append(out.Postings, pp)
	}
	return out
}

// pbPlugin converts an installed plugin instance.
func pbPlugin(p *views.Plugin) *viewsv1.Plugin {
	return &viewsv1.Plugin{
		Instance: p.Instance, Image: p.Image, ImageDigest: p.Digest,
		Capabilities: p.Capabilities, RequestedCapabilities: p.Requested,
		Trust: viewsv1.SignatureTrust(enumNumber(int(p.Trust))), Signer: p.Signer, TrustReason: p.TrustReason,
		UntrustedSigners: p.UntrustedSigners,
		Phase:            p.Phase, Ready: p.Ready, MarketData: p.MarketData, RequestedMarketData: p.RequestsMarketData,
		FiefInstruments: p.FiefInstruments, RequestedFiefInstruments: p.RequestsFiefInstruments,
		BondTerms: p.BondTerms, RequestedBondTerms: p.RequestsBondTerms,
		IndexLevels: p.IndexLevels, RequestedIndexLevels: p.RequestsIndexLevels,
		IndexReadings: p.IndexReadings, RequestedIndexReadings: p.RequestsIndexReadings,
		Institutions: p.Institutions, ApprovedInstitutions: p.ApprovedInstitutions,
	}
}

// pbLot converts an open lot with the removed instances behind it.
func pbLot(l *ledger.Lot, removed []string) *viewsv1.Lot {
	return &viewsv1.Lot{
		Instrument: pbInstrument(l.Instrument), Opened: pbDate(l.Opened), Quantity: l.Quantity.String(),
		Cost: pbMoney(l.Cost), Opening: l.Opening, OriginSource: l.Origin.Source, OriginExternalId: l.Origin.ExternalID,
		NoLongerUpdated: len(removed) > 0, RemovedInstances: removed,
	}
}

// pbCheck converts a balance assertion check.
func pbCheck(c *ledgerapp.AssertionCheck) *viewsv1.AssertionCheck {
	return &viewsv1.AssertionCheck{
		Date: pbDate(c.Assertion.Date), Book: pbBook(c.Assertion.Book), Reported: c.Assertion.Balance.String(),
		Derived: c.Derived.String(), Status: viewsv1.AssertionStatus(enumNumber(int(c.Status))),
		Entered: c.Assertion.Entered,
	}
}

// pbPriceCheck converts a price check. Its instrument is written ISIN/symbol
// in the valuation context, and an ISIN never holds a slash. A currency
// mismatch has no relative difference (D-111).
func pbPriceCheck(c *valuation.PriceCheck) *viewsv1.PriceCheck {
	isin, symbol, _ := strings.Cut(c.CrossCheck.Instrument, "/")
	out := &viewsv1.PriceCheck{
		Date: pbDate(c.CrossCheck.Date), Instrument: &viewsv1.Instrument{Isin: isin, Symbol: symbol},
		Price: pbMoney(c.Price.Close), PriceSource: c.Price.Source, PriceDate: pbDate(c.Price.Date),
		CrossCheck: pbMoney(c.CrossCheck.Close), CrossCheckSource: c.CrossCheck.Source,
		Status: viewsv1.PriceCheckStatus(enumNumber(int(c.Status))), Threshold: c.Threshold.String(),
		Acknowledged: c.Acknowledged,
	}
	if c.Status != valuation.PriceCurrencyMismatch {
		out.RelativeDifference = c.Difference.String()
	}
	return out
}

// pbValuation converts a stored valuation of a holding with its three
// values; a missing net or liquidation value is unset, with its reason.
func pbValuation(v *valuation.HoldingValuation) *viewsv1.Valuation {
	out := &viewsv1.Valuation{
		Date: pbDate(v.Date), Instrument: pbInstrument(v.Instrument), Basis: viewsv1.ValuationBasis(enumNumber(int(v.Basis))),
		Source: v.Source, Value: pbMoney(v.Value), ValueReporting: pbMoney(v.Reporting),
	}
	if v.NetValued() {
		out.NetReporting = pbMoney(v.Net)
	} else {
		out.NetMissing = v.NetMissing.String()
	}
	if v.LiquidationValued() {
		out.LiquidationReporting = pbMoney(v.Liquidation)
	} else {
		out.LiquidationMissing = v.LiquidationMissing.String()
	}
	return out
}

// pbTotals converts totals per date; a missing net or liquidation total is
// unset.
func pbTotals(ts []views.DateTotal) []*viewsv1.DateTotal {
	out := make([]*viewsv1.DateTotal, 0, len(ts))
	for i := range ts {
		t := &ts[i]
		total := &viewsv1.DateTotal{
			Date: pbDate(t.Date), ValueReporting: pbMoney(t.Reporting), ByCurrency: pbMonies(t.ByCurrency),
			CashReporting: pbMoney(t.Cash), CashUnconverted: t.CashUnconverted,
		}
		if !t.NetMissing {
			total.NetReporting = pbMoney(t.Net)
			if !t.NetOffset.Currency().IsZero() {
				total.NetOffsetReporting = pbMoney(t.NetOffset)
			}
		}
		if !t.LiquidationMissing {
			total.LiquidationReporting = pbMoney(t.Liquidation)
			if !t.LiquidationOffset.Currency().IsZero() {
				total.LiquidationOffsetReporting = pbMoney(t.LiquidationOffset)
			}
		}
		out = append(out, total)
	}
	return out
}

// pbStatus converts an account's valuation status; a never-valued account
// has no valued-through date.
func pbStatus(s *valuationapp.ValuationStatus) *viewsv1.ValuationStatus {
	out := &viewsv1.ValuationStatus{AccountId: string(s.Account), ValuedThrough: pbDate(s.ValuedThrough), Pending: s.Pending, Running: s.Running}
	for i := range s.Missing {
		m := &s.Missing[i]
		in := &viewsv1.MissingInput{Instrument: pbInstrument(m.Instrument), Date: pbDate(m.Date), Reason: m.Reason.String(), Loading: m.Loading}
		if !m.Reading.IsZero() {
			in.Index, in.Month = m.Reading.Kind.String(), fmt.Sprintf("%04d-%02d", m.Reading.Year, int(m.Reading.Month))
		}
		out.MissingInputs = append(out.MissingInputs, in)
	}
	return out
}

// pbAllocation converts an allocation on a date with its unvalued holdings.
func pbAllocation(a *app.AllocationOn) *viewsv1.GetAllocationResponse {
	out := &viewsv1.GetAllocationResponse{
		Date: pbDate(a.Date), By: viewsv1.AllocationDimension(enumNumber(int(a.Allocation.By))), TotalReporting: pbMoney(a.Allocation.Total),
		Value:  viewsv1.ValueKind(enumNumber(int(a.Kind))),
		Groups: make([]*viewsv1.AllocationGroup, 0, len(a.Allocation.Groups)), Unvalued: make([]*viewsv1.UnvaluedHolding, 0, len(a.Unvalued)),
	}
	for _, g := range a.Allocation.Groups {
		out.Groups = append(out.Groups, &viewsv1.AllocationGroup{Key: g.Key, ValueReporting: pbMoney(g.Reporting)})
	}
	for i := range a.Unvalued {
		u := &a.Unvalued[i]
		pb := &viewsv1.UnvaluedHolding{AccountId: string(u.Account), Missing: u.Missing}
		if u.Cash.Currency().IsZero() {
			pb.Instrument, pb.Quantity = pbInstrument(u.Holding.Instrument), u.Holding.Quantity.String()
		} else {
			pb.Cash = pbMoney(u.Cash)
		}
		out.Unvalued = append(out.Unvalued, pb)
	}
	return out
}

// parseOptionalDate reads a request's YYYY-MM-DD date; empty is the zero
// date.
func parseOptionalDate(s string) (kernel.Date, error) {
	if s == "" {
		return kernel.Date{}, nil
	}
	return parseDate(s)
}

// pbPerformance converts the portfolio's performance series.
func pbPerformance(p *app.Performance, reporting kernel.Currency) *viewsv1.GetPerformanceResponse {
	out := &viewsv1.GetPerformanceResponse{
		From: pbDate(p.From), To: pbDate(p.To), Gap: viewsv1.PerformanceGap(enumNumber(int(p.Series.Gap))),
		RevaluationPending: p.Pending, ReportingCurrency: reporting.String(), DefaultFrom: pbDate(p.Start), ChosenFrom: pbDate(p.Chosen),
		Days:      make([]*viewsv1.PerformanceDay, 0, len(p.Series.Days)),
		Transfers: pbTransfers(p.Series.Transfers),
	}
	for i := range p.Series.Days {
		d := &p.Series.Days[i]
		out.Days = append(out.Days, &viewsv1.PerformanceDay{
			Date: pbDate(d.Date), Index: d.Index.String(), ValueReporting: pbMoney(d.Value), HoldingsReporting: pbMoney(d.Holdings),
			CashReporting: pbMoney(d.Cash), InTransitReporting: pbMoney(d.InTransit), FlowReporting: pbMoney(d.Flow),
		})
	}
	return out
}

// pbPeriodChange converts how the portfolio's value changed over a period.
func pbPeriodChange(c *app.PeriodChange, reporting kernel.Currency) *viewsv1.GetPeriodChangeResponse {
	return &viewsv1.GetPeriodChangeResponse{
		From: pbDate(c.From), To: pbDate(c.To), Opening: pbDate(c.Opening),
		Gross: pbValueChange(&c.Gross), Net: pbValueChange(&c.Net), Liquidation: pbValueChange(&c.Liquidation),
		ReturnPercent: c.Return.String(), DepositsReporting: pbMoney(c.Deposits), WithdrawalsReporting: pbMoney(c.Withdrawals),
		NetDepositsReporting: pbMoney(c.NetDeposits), ReportingCurrency: reporting.String(), RevaluationPending: c.Pending,
	}
}

// pbValueChange converts the change of one value over a period, nil for a
// value the period lacks.
func pbValueChange(c *views.ValueChange) *viewsv1.ValueChange {
	if !c.Known {
		return nil
	}
	out := &viewsv1.ValueChange{StartReporting: pbMoney(c.Start), EndReporting: pbMoney(c.End), ChangeReporting: pbMoney(c.Change)}
	if c.HasPercent {
		out.ChangePercent = c.Percent.String()
	}
	return out
}

// pbTransfers converts transfers between the owner's accounts (D-105).
func pbTransfers(ts []views.Transfer) []*viewsv1.Transfer {
	out := make([]*viewsv1.Transfer, 0, len(ts))
	for i := range ts {
		w, d := &ts[i].Withdrawal, &ts[i].Deposit
		out = append(out, &viewsv1.Transfer{
			WithdrawalAccountId: string(w.Account), WithdrawalDate: pbDate(w.Date),
			DepositAccountId: string(d.Account), DepositDate: pbDate(d.Date), Amount: pbMoney(d.Amount),
			WithdrawalSource: w.Key.Source, WithdrawalExternalId: w.Key.ExternalID,
			DepositSource: d.Key.Source, DepositExternalId: d.Key.ExternalID,
		})
	}
	return out
}

// pbBrokenTransfers converts confirmed transfers a correction broke
// (D-131): the amount is the deposit's, or minus the withdrawal's when the
// deposit is no longer one, and unset when neither leg is a cash flow.
func pbBrokenTransfers(ts []views.Transfer) []*viewsv1.Transfer {
	out := pbTransfers(ts)
	for i := range ts {
		w, d := &ts[i].Withdrawal, &ts[i].Deposit
		switch {
		case !d.Amount.Currency().IsZero():
		case !w.Amount.Currency().IsZero():
			out[i].Amount = pbMoney(w.Amount.Neg())
		default:
			out[i].Amount = nil
		}
	}
	return out
}

// pbModelPortfolio converts the model portfolio, its rebased backtest and
// its drawdowns.
func pbModelPortfolio(m *app.ModelPortfolio) *viewsv1.GetModelPortfolioResponse {
	r := &m.Report
	out := &viewsv1.GetModelPortfolioResponse{
		From: pbDate(m.From), To: pbDate(m.To), ReportingCurrency: r.Reporting.String(),
		Targets:         make([]*viewsv1.ModelTarget, 0, len(r.Model.Targets)),
		Days:            make([]*viewsv1.BacktestDay, 0, len(m.Line)),
		Drawdown:        pbDrawdown(&r.Drawdown),
		TargetHistories: make([]*viewsv1.ModelTargetHistory, 0, len(r.Targets)),
	}
	if days := r.Backtest.Days; len(days) > 0 {
		out.BacktestStart, out.BacktestEnd = pbDate(days[0].Date), pbDate(days[len(days)-1].Date)
	}
	for i := range r.Model.Targets {
		out.Targets = append(out.Targets, pbModelTarget(&r.Model.Targets[i]))
	}
	for _, p := range m.Line {
		out.Days = append(out.Days, &viewsv1.BacktestDay{Date: pbDate(p.Date), Index: p.Value.String()})
	}
	for i := range r.Targets {
		t := &r.Targets[i]
		out.TargetHistories = append(out.TargetHistories, &viewsv1.ModelTargetHistory{
			Target: pbModelTarget(&t.Target), FirstDate: pbDate(t.First), LastDate: pbDate(t.Last),
			Gap: viewsv1.ModelHistoryGap(enumNumber(int(t.Missing))), Drawdown: pbDrawdown(&t.Drawdown),
		})
	}
	return out
}

// pbModelTarget converts one model target. An instrument's name is
// "ISIN/symbol", as the ledger writes it.
func pbModelTarget(t *portfolio.Target) *viewsv1.ModelTarget {
	out := &viewsv1.ModelTarget{Kind: viewsv1.ModelTargetKind(enumNumber(int(t.Kind))), WeightPercent: t.Weight.String()}
	switch t.Kind {
	case portfolio.TargetInstrument:
		isin, symbol, _ := strings.Cut(t.Name, "/")
		out.Instrument = &viewsv1.Instrument{Isin: isin, Symbol: symbol}
	case portfolio.TargetIndex:
		out.Index, out.Currency = t.Name, t.Currency.String()
	}
	return out
}

// pbDrawdown converts a max drawdown; the zero one, of no days, is unset.
func pbDrawdown(d *portfolio.Drawdown) *viewsv1.Drawdown {
	if d.Peak.IsZero() {
		return nil
	}
	return &viewsv1.Drawdown{
		PeakDate: pbDate(d.Peak), TroughDate: pbDate(d.Trough),
		PeakValue: d.PeakValue.String(), TroughValue: d.TroughValue.String(), Depth: d.Depth.String(),
	}
}

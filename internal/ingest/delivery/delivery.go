// Package delivery is the connector side of the connector contract
// (D-49): it writes a connector's mapping, prices, FX rates, index
// readings, index levels and ingest mode as openfief.connector.v1 messages, the reverse of what the core's
// internal/ingest/connectrpc reads. First-party connector plugins under
// plugins/ use it, so their institution adapters stay in internal/ and
// their binaries stay thin.
//
// Every amount, rate and quantity is written as an exact decimal string,
// every date as YYYY-MM-DD, as the contract requires.
package delivery

import (
	"errors"
	"fmt"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
)

// Errors writing a delivery.
var (
	// ErrUnknownValue reports a domain value with no contract counterpart,
	// such as the zero transaction kind.
	ErrUnknownValue = errors.New("value has no connector contract form")
	// ErrNoMode reports a request without a known ingest mode.
	ErrNoMode = errors.New("no ingest mode")
)

// Mode reads the ingest mode of a Sync or ImportFile request.
func Mode(m connectorv1.Mode) (ingest.Mode, error) {
	switch m {
	case connectorv1.Mode_MODE_OPENING:
		return ingest.ModeOpening, nil
	case connectorv1.Mode_MODE_TRANSACTIONS:
		return ingest.ModeTransactions, nil
	case connectorv1.Mode_MODE_UNSPECIFIED:
	}
	return 0, fmt.Errorf("%w: %s", ErrNoMode, m)
}

// ErrMalformedOpeningCash reports an ImportFile header whose opening cash
// doesn't parse as an exact amount in a currency.
var ErrMalformedOpeningCash = errors.New("malformed opening_cash")

// OpeningCash reads the cash balance the owner entered with an ImportFile
// header (D-136): the zero Money when the header carries none.
func OpeningCash(h *connectorv1.FileHeader) (kernel.Money, error) {
	m := h.GetOpeningCash()
	if m == nil {
		return kernel.Money{}, nil
	}
	c, err := kernel.ParseCurrency(m.GetCurrency())
	if err != nil {
		return kernel.Money{}, fmt.Errorf("%w: currency: %w", ErrMalformedOpeningCash, err)
	}
	cash, err := kernel.ParseMoney(m.GetAmount(), c)
	if err != nil {
		return kernel.Money{}, fmt.Errorf("%w: amount: %w", ErrMalformedOpeningCash, err)
	}
	return cash, nil
}

// FromMapping writes a mapping as a delivery for batch from institution:
// its transactions, balance assertions, ingest problems and cross-check
// prices, in order. Cross-check prices go in cross_check_prices, never in
// prices, so the core keeps them apart from the market-data connector's
// (D-22). Entries a broker connector named by broker account follow, with
// broker_account set instead of account_id, and every broker account the
// mapping reports is listed in broker_accounts (D-72).
func FromMapping(batch, institution string, m *ingest.Mapping) (*connectorv1.Delivery, error) {
	d := &connectorv1.Delivery{BatchId: batch, Institution: institution}
	for i := range m.Transactions {
		t, err := transaction(&m.Transactions[i])
		if err != nil {
			return nil, fmt.Errorf("transactions[%d]: %w", i, err)
		}
		d.Transactions = append(d.Transactions, t)
	}
	for i := range m.Assertions {
		a, err := assertion(&m.Assertions[i])
		if err != nil {
			return nil, fmt.Errorf("balance_assertions[%d]: %w", i, err)
		}
		d.BalanceAssertions = append(d.BalanceAssertions, a)
	}
	for i, p := range m.Problems {
		pb, err := problem(p)
		if err != nil {
			return nil, fmt.Errorf("problems[%d]: %w", i, err)
		}
		d.Problems = append(d.Problems, pb)
	}
	for i := range m.CrossCheckPrices {
		c := &m.CrossCheckPrices[i]
		d.CrossCheckPrices = append(d.CrossCheckPrices, Price(c.Instrument, c.Date, c.Close, nil))
	}
	if err := byBrokerAccount(d, m); err != nil {
		return nil, err
	}
	if err := tickers(d, m); err != nil {
		return nil, err
	}
	d.InstrumentNames = instrumentNames(m.Names)
	return d, nil
}

// instrumentNames writes the first valid display name of each instrument
// among names (ledger.FirstDeliveredNames, D-197).
func instrumentNames(names []ledger.InstrumentName) []*connectorv1.InstrumentName {
	first := ledger.FirstDeliveredNames(names)
	if len(first) == 0 {
		return nil
	}
	out := make([]*connectorv1.InstrumentName, 0, len(first))
	for _, n := range first {
		out = append(out, &connectorv1.InstrumentName{Isin: n.ISIN.String(), Name: n.Name})
	}
	return out
}

// tickers adds to d the tickers m names instruments by, their entries and
// their assertions, those named by broker account with broker_account set
// (D-116, D-155).
func tickers(d *connectorv1.Delivery, m *ingest.Mapping) error {
	for i := range m.Tickers {
		t := &m.Tickers[i]
		if err := t.Validate(); err != nil {
			return fmt.Errorf("tickers[%d]: %w", i, err)
		}
		d.Tickers = append(d.Tickers, &connectorv1.Ticker{Symbol: t.Symbol, Code: t.Code, Country: t.Country, Name: t.Name})
	}
	for i := range m.TickerEntries {
		t, err := tickerEntry(&m.TickerEntries[i])
		if err != nil {
			return fmt.Errorf("ticker_transactions[%d]: %w", i, err)
		}
		d.TickerTransactions = append(d.TickerTransactions, t)
	}
	for i := range m.ByBrokerAccount {
		e := &m.ByBrokerAccount[i]
		for j := range e.TickerEntries {
			t, err := tickerEntry(&e.TickerEntries[j])
			if err != nil {
				return fmt.Errorf("broker account %d ticker_transactions[%d]: %w", i, j, err)
			}
			t.AccountId, t.BrokerAccount = "", string(e.Account)
			d.TickerTransactions = append(d.TickerTransactions, t)
		}
	}
	return tickerAssertions(d, m)
}

// tickerAssertions adds to d the ticker assertions of m (D-155), those
// named by broker account with broker_account set, after checking each.
func tickerAssertions(d *connectorv1.Delivery, m *ingest.Mapping) error {
	add := func(a *ingest.TickerAssertion, broker ingest.BrokerAccountID) error {
		if err := a.Validate(); err != nil {
			return fmt.Errorf("ticker assertion: %w", err)
		}
		out := &connectorv1.TickerAssertion{
			Symbol: a.Symbol, AccountId: string(a.Account), Date: a.Date.String(), Quantity: a.Quantity.String(), Ref: a.Ref,
		}
		if broker != "" {
			out.AccountId, out.BrokerAccount = "", string(broker)
		}
		d.TickerAssertions = append(d.TickerAssertions, out)
		return nil
	}
	for i := range m.TickerAssertions {
		if err := add(&m.TickerAssertions[i], ""); err != nil {
			return fmt.Errorf("ticker_assertions[%d]: %w", i, err)
		}
	}
	for i := range m.ByBrokerAccount {
		e := &m.ByBrokerAccount[i]
		for j := range e.TickerAssertions {
			if err := add(&e.TickerAssertions[j], e.Account); err != nil {
				return fmt.Errorf("broker account %d ticker_assertions[%d]: %w", i, j, err)
			}
		}
	}
	return nil
}

// tickerEntry writes one ticker entry, after checking that it books a
// valid transaction.
func tickerEntry(e *ingest.TickerEntry) (*connectorv1.TickerTransaction, error) {
	if err := e.Validate(); err != nil {
		return nil, fmt.Errorf("ticker entry: %w", err)
	}
	kind, err := transactionKind(e.Kind)
	if err != nil {
		return nil, err
	}
	out := &connectorv1.TickerTransaction{
		Symbol:    e.Symbol,
		Key:       &connectorv1.TransactionKey{Source: e.Header.Key.Source, ExternalId: e.Header.Key.ExternalID},
		AccountId: string(e.Header.Account), Kind: kind, Date: e.Header.Date.String(),
		Description: e.Description, Ref: e.Ref,
	}
	if e.PricedByListing() {
		out.OpenPrice = e.OpenPrice.String()
	} else {
		out.Amount = money(e.Amount)
	}
	if !e.Quantity.IsZero() {
		out.Quantity = e.Quantity.String()
	}
	if !e.Charge.IsZero() {
		out.Charge = money(e.Charge)
	}
	if !e.Opened.IsZero() {
		out.LotOpened = e.Opened.String()
	}
	return out, nil
}

// byBrokerAccount adds to d the entries m names by broker account, each
// with broker_account set and no account_id, and every broker account m
// reports (D-72).
func byBrokerAccount(d *connectorv1.Delivery, m *ingest.Mapping) error {
	for _, id := range ingest.ReportedBrokerAccounts(m) {
		d.BrokerAccounts = append(d.BrokerAccounts, &connectorv1.BrokerAccount{Id: string(id)})
	}
	for i := range m.ByBrokerAccount {
		e := &m.ByBrokerAccount[i]
		for j := range e.Transactions {
			t, err := transaction(&e.Transactions[j])
			if err != nil {
				return fmt.Errorf("broker account %d transactions[%d]: %w", i, j, err)
			}
			t.AccountId, t.BrokerAccount = "", string(e.Account)
			d.Transactions = append(d.Transactions, t)
		}
		for j := range e.Assertions {
			a, err := assertion(&e.Assertions[j])
			if err != nil {
				return fmt.Errorf("broker account %d balance_assertions[%d]: %w", i, j, err)
			}
			a.AccountId, a.BrokerAccount = "", string(e.Account)
			d.BalanceAssertions = append(d.BalanceAssertions, a)
		}
	}
	return nil
}

// FXRates writes FX rates to PLN, in order. Their source is the
// connector's own and is not part of the contract.
func FXRates(rates []valuation.FXRate) []*connectorv1.FxRate {
	out := make([]*connectorv1.FxRate, 0, len(rates))
	for _, r := range rates {
		out = append(out, &connectorv1.FxRate{Currency: r.Currency.String(), Date: r.Date.String(), Rate: r.Rate.String(), Base: r.Base.String()})
	}
	return out
}

// Price writes the end-of-day close of one unit of in on a date (D-21), in
// the currency the instrument is quoted in, with the units traded on that day
// (D-273), nil when the connector doesn't know them. Its source is the
// connector's own and is not part of the contract.
func Price(in ledger.Instrument, on kernel.Date, closing kernel.Money, volume *kernel.Quantity) *connectorv1.Price {
	p := &connectorv1.Price{
		Instrument: &connectorv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol},
		Date:       on.String(), Close: money(closing),
	}
	if volume != nil {
		units := volume.String()
		p.Volume = &units
	}
	return p
}

// IndexLevel writes the closing level of the market index named index on a
// date.
func IndexLevel(index string, on kernel.Date, level kernel.Decimal) *connectorv1.IndexLevel {
	return &connectorv1.IndexLevel{Index: index, Date: on.String(), Level: level.String()}
}

// IndexReadings writes monthly period index readings (D-9), in order, each
// dated on the first day of its month: for CPI the month it measures, for
// the NBP reference rate the month whose interest periods it sets. Their
// source is the connector's own and is not part of the contract.
func IndexReadings(readings []valuation.IndexReading) ([]*connectorv1.IndexReading, error) {
	out := make([]*connectorv1.IndexReading, 0, len(readings))
	for i := range readings {
		r := &readings[i]
		var index connectorv1.Index
		switch r.Kind {
		case valuation.CPI:
			index = connectorv1.Index_INDEX_CPI
		case valuation.ReferenceRate:
			index = connectorv1.Index_INDEX_REFERENCE_RATE
		default:
			return nil, fmt.Errorf("index_readings[%d]: %w: index %s", i, ErrUnknownValue, r.Kind)
		}
		first, err := kernel.NewDate(r.Year, r.Month, 1)
		if err != nil {
			return nil, fmt.Errorf("index_readings[%d]: %w", i, err)
		}
		out = append(out, &connectorv1.IndexReading{Index: index, Date: first.String(), Value: r.Value.String()})
	}
	return out, nil
}

// transaction writes one transaction.
func transaction(t *ledger.Transaction) (*connectorv1.Transaction, error) {
	kind, err := transactionKind(t.Kind)
	if err != nil {
		return nil, err
	}
	out := &connectorv1.Transaction{
		Key:       &connectorv1.TransactionKey{Source: t.Key.Source, ExternalId: t.Key.ExternalID},
		AccountId: string(t.Account), Kind: kind, Date: t.Date.String(),
		LotOpened: optionalDate(t.LotOpened), Description: t.Description,
	}
	for i := range t.Postings {
		p, err := posting(&t.Postings[i])
		if err != nil {
			return nil, fmt.Errorf("postings[%d]: %w", i, err)
		}
		out.Postings = append(out.Postings, p)
	}
	return out, nil
}

// posting writes one posting; only a holding posting carries a quantity.
func posting(p *ledger.Posting) (*connectorv1.Posting, error) {
	b, err := book(p.Book)
	if err != nil {
		return nil, err
	}
	out := &connectorv1.Posting{Book: b, Amount: money(p.Amount)}
	if p.Book.Kind == ledger.BookHolding {
		out.Quantity = p.Quantity.String()
	}
	return out, nil
}

// assertion writes one balance assertion.
func assertion(a *ledger.BalanceAssertion) (*connectorv1.BalanceAssertion, error) {
	b, err := book(a.Book)
	if err != nil {
		return nil, err
	}
	return &connectorv1.BalanceAssertion{
		AccountId: string(a.Account), Date: a.Date.String(), Book: b, Balance: a.Balance.String(),
	}, nil
}

// book writes a ledger account: a holding names its instrument, any other
// kind its currency.
func book(b ledger.Book) (*connectorv1.Book, error) {
	kind, err := bookKind(b.Kind)
	if err != nil {
		return nil, err
	}
	if b.Kind == ledger.BookHolding {
		return &connectorv1.Book{Kind: kind, Instrument: &connectorv1.Instrument{
			Isin: b.Instrument.ISIN.String(), Symbol: b.Instrument.Symbol,
		}}, nil
	}
	return &connectorv1.Book{Kind: kind, Currency: b.Currency.String()}, nil
}

// money writes an amount with its currency.
func money(m kernel.Money) *connectorv1.Money {
	return &connectorv1.Money{Amount: m.Amount().String(), Currency: m.Currency().String()}
}

// optionalDate writes a date, or "" for the zero date.
func optionalDate(d kernel.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.String()
}

// bookKind writes a ledger account kind.
func bookKind(k ledger.BookKind) (connectorv1.BookKind, error) {
	switch k {
	case ledger.BookCash:
		return connectorv1.BookKind_BOOK_KIND_CASH, nil
	case ledger.BookHolding:
		return connectorv1.BookKind_BOOK_KIND_HOLDING, nil
	case ledger.BookFee:
		return connectorv1.BookKind_BOOK_KIND_FEE, nil
	case ledger.BookWithholdingTax:
		return connectorv1.BookKind_BOOK_KIND_WITHHOLDING_TAX, nil
	case ledger.BookFX:
		return connectorv1.BookKind_BOOK_KIND_FX, nil
	case ledger.BookEquity:
		return connectorv1.BookKind_BOOK_KIND_EQUITY, nil
	case ledger.BookIncome:
		return connectorv1.BookKind_BOOK_KIND_INCOME, nil
	}
	return 0, fmt.Errorf("%w: ledger account kind %d", ErrUnknownValue, k)
}

// transactionKinds returns a map of every ledger transaction kind to the contract's.
func transactionKinds() map[ledger.TransactionKind]connectorv1.TransactionKind {
	return map[ledger.TransactionKind]connectorv1.TransactionKind{
		ledger.KindBuy:          connectorv1.TransactionKind_TRANSACTION_KIND_BUY,
		ledger.KindSell:         connectorv1.TransactionKind_TRANSACTION_KIND_SELL,
		ledger.KindDividend:     connectorv1.TransactionKind_TRANSACTION_KIND_DIVIDEND,
		ledger.KindFee:          connectorv1.TransactionKind_TRANSACTION_KIND_FEE,
		ledger.KindFXConversion: connectorv1.TransactionKind_TRANSACTION_KIND_FX_CONVERSION,
		ledger.KindDeposit:      connectorv1.TransactionKind_TRANSACTION_KIND_DEPOSIT,
		ledger.KindWithdrawal:   connectorv1.TransactionKind_TRANSACTION_KIND_WITHDRAWAL,
		ledger.KindOpeningLot:   connectorv1.TransactionKind_TRANSACTION_KIND_OPENING_LOT,
		ledger.KindInterest:     connectorv1.TransactionKind_TRANSACTION_KIND_INTEREST,
		ledger.KindDeletion:     connectorv1.TransactionKind_TRANSACTION_KIND_DELETION,
		ledger.KindRedemption:   connectorv1.TransactionKind_TRANSACTION_KIND_REDEMPTION,
		ledger.KindCashIncome:   connectorv1.TransactionKind_TRANSACTION_KIND_CASH_INCOME,
	}
}

// transactionKind writes a transaction kind.
func transactionKind(k ledger.TransactionKind) (connectorv1.TransactionKind, error) {
	if kind, ok := transactionKinds()[k]; ok {
		return kind, nil
	}
	return 0, fmt.Errorf("%w: transaction kind %d", ErrUnknownValue, k)
}

// problem writes one ingest problem.
func problem(p ingest.Problem) (*connectorv1.Problem, error) {
	var kind connectorv1.ProblemKind
	switch p.Kind {
	case ingest.ProblemUnsupported:
		kind = connectorv1.ProblemKind_PROBLEM_KIND_UNSUPPORTED
	case ingest.ProblemSkipped:
		kind = connectorv1.ProblemKind_PROBLEM_KIND_SKIPPED
	default:
		return nil, fmt.Errorf("%w: problem kind %d", ErrUnknownValue, p.Kind)
	}
	return &connectorv1.Problem{Kind: kind, Ref: p.Ref, Reason: p.Reason}, nil
}

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/arkadiuss/openfief/internal/ingest/treasurybonds"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/valuation"
	connectorv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/connector/v1/connectorv1connect"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

// coreToken is what the fake verifier takes for the core's token.
const coreToken = "synthetic-core-token"

type fakeVerifier struct{}

func (fakeVerifier) VerifyCore(_ context.Context, token string) error {
	if token != coreToken {
		return openfief.ErrNotCore
	}
	return nil
}

// coreClient is the generated client, as a struct so helpers return no
// interface.
type coreClient struct {
	connectorv1connect.ConnectorServiceClient
}

// fakeCPI serves synthetic CPI: 2.9% for every month of 2025, and January
// to September 2026 at 4.1%.
type fakeCPI struct{ err error }

func (f fakeCPI) CPI(_ context.Context, year int) ([]valuation.IndexReading, error) {
	if f.err != nil {
		return nil, f.err
	}
	months, value := 12, kernel.NewDecimal(29, -3)
	switch {
	case year == 2026:
		months, value = 9, kernel.NewDecimal(41, -3)
	case year > 2026:
		months = 0
	}
	out := make([]valuation.IndexReading, 0, months)
	for m := time.January; int(m) <= months; m++ {
		out = append(out, valuation.IndexReading{Kind: valuation.CPI, Year: year, Month: m, Value: value})
	}
	return out, nil
}

// fakeRates serves two synthetic reference rate changes: 4.00% from
// 2025-12-04, then 3.75% from 2026-03-05.
type fakeRates struct{ err error }

func (f fakeRates) ReferenceRates(context.Context) ([]pl.RateChange, error) {
	return []pl.RateChange{
		{From: mustDate("2025-12-04"), Rate: kernel.NewDecimal(4, -2)},
		{From: mustDate("2026-03-05"), Rate: kernel.NewDecimal(375, -4)},
	}, f.err
}

// mustDate parses a date that is valid by construction.
func mustDate(s string) kernel.Date {
	d, err := kernel.ParseDate(s)
	if err != nil {
		return kernel.Date{}
	}
	return d
}

// registryEDO is the synthetic registry ISIN fakePublished lists for
// EDO0536 (D-214).
const registryEDO = "PL9999000018"

// fakePublished serves synthetic published data: EDO0536 at 6.11% and a
// 2.22% margin, with the registry ISIN registryEDO, and TOS0529 at 4.33%,
// with none listed yet, or err.
type fakePublished struct{ err error }

func (f fakePublished) Published(context.Context) (*pl.Published, error) {
	if f.err != nil {
		return nil, f.err
	}
	edo, err1 := pl.ParseSeries("EDO0536")
	tos, err2 := pl.ParseSeries("TOS0529")
	if err := errors.Join(err1, err2); err != nil {
		return nil, err
	}
	return &pl.Published{
		Rates: []pl.PublishedRates{
			{Series: edo, FirstPeriodRate: kernel.NewDecimal(611, -4), Margin: kernel.NewDecimal(222, -4)},
			{Series: tos, FirstPeriodRate: kernel.NewDecimal(433, -4)},
		},
		ISINs: []pl.PublishedISIN{{Series: edo, ISIN: registryEDO}},
		Attribution: pl.Attribution{
			Publisher: "Ministerstwo Finansów", Dataset: "Dane dotyczące obligacji detalicznych", License: "CC BY 4.0",
			URL: "https://www.example.org/attachment/x", Made: mustDate("2026-10-26"),
			Fetched: time.Date(2026, time.October, 29, 6, 0, 0, 0, time.UTC), Processing: "read",
		},
	}, nil
}

// TestImportBondLotsPublishedTerms enters lots without some or all of their
// series' terms: the connector delivers the published first-period rate and
// margin with their attribution, and the reviewed table's fee (D-97); terms
// the owner entered win over the published ones and carry no attribution.
// Either way the series is its registry ISIN (D-214).
func TestImportBondLotsPublishedTerms(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	edo := &connectorv1.Instrument{Isin: registryEDO, Symbol: "EDO0536"}
	pln := func(amount string) *connectorv1.Money { return &connectorv1.Money{Amount: amount, Currency: "PLN"} }
	attribution := func(processing string) *connectorv1.BondTermsAttribution {
		return &connectorv1.BondTermsAttribution{
			Publisher: "Ministerstwo Finansów", Dataset: "Dane dotyczące obligacji detalicznych", License: "CC BY 4.0",
			Url: "https://www.example.org/attachment/x", Made: "2026-10-26", Fetched: "2026-10-29T06:00:00Z", Processing: processing,
		}
	}
	tests := []struct {
		name   string
		change func(l *connectorv1.BondLot)
		want   *connectorv1.BondTerms
	}{
		{
			name:   "no terms: published rates, the table's fee",
			change: func(l *connectorv1.BondLot) { l.FirstPeriodRate, l.Margin, l.EarlyRedemptionFee = "", "", nil },
			want: &connectorv1.BondTerms{
				Instrument: edo, FirstPeriodRate: "0.0611", Margin: "0.0222", EarlyRedemptionFee: pln("3"),
				FeeSource:   connectorv1.BondFeeSource_BOND_FEE_SOURCE_TABLE,
				Attribution: attribution("read; the early-redemption fee is not in the data: OpenFief took it from its reviewed table of the issue letters"),
			},
		},
		{
			name:   "the fee entered: published rates",
			change: func(l *connectorv1.BondLot) { l.FirstPeriodRate, l.Margin = "", "" },
			want: &connectorv1.BondTerms{
				Instrument: edo, FirstPeriodRate: "0.0611", Margin: "0.0222", EarlyRedemptionFee: pln("2"),
				FeeSource:   connectorv1.BondFeeSource_BOND_FEE_SOURCE_ENTERED,
				Attribution: attribution("read; the early-redemption fee is not in the data: the owner entered it"),
			},
		},
		{
			name:   "the rates entered override: the table's fee, no attribution",
			change: func(l *connectorv1.BondLot) { l.EarlyRedemptionFee = nil },
			want: &connectorv1.BondTerms{
				Instrument: edo, FirstPeriodRate: "0.06", Margin: "0.02", EarlyRedemptionFee: pln("3"),
				FeeSource: connectorv1.BondFeeSource_BOND_FEE_SOURCE_TABLE,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lot := edoLot()
			tt.change(lot)
			resp, err := client.ImportBondLots(t.Context(), asCore(&connectorv1.ImportBondLotsRequest{
				BatchId: "b-1", AccountId: "acc-bonds", Lots: []*connectorv1.BondLot{lot},
			}))
			if err != nil {
				t.Fatalf("ImportBondLots: %v", err)
			}
			if diff := cmp.Diff([]*connectorv1.BondTerms{tt.want}, resp.Msg.GetDelivery().GetBondTerms(), protocmp.Transform()); diff != "" {
				t.Errorf("bond terms (-want +got):\n%s", diff)
			}
		})
	}
}

// TestImportBondLotsPublishedDataUnavailable refuses a lot left to the
// published data as Unavailable when the data can't be read, so the owner
// can try again.
func TestImportBondLotsPublishedDataUnavailable(t *testing.T) {
	t.Parallel()
	today := mustDate("2026-10-29")
	c := &connector{published: fakePublished{err: errOutage}, today: func() kernel.Date { return today }}
	lot := edoLot()
	lot.FirstPeriodRate, lot.Margin = "", ""
	_, err := c.ImportBondLots(t.Context(), connect.NewRequest(&connectorv1.ImportBondLotsRequest{
		BatchId: "b-1", AccountId: "acc-bonds", Lots: []*connectorv1.BondLot{lot},
	}))
	if connect.CodeOf(err) != connect.CodeUnavailable {
		t.Errorf("ImportBondLots = %v, want Unavailable", err)
	}
}

// TestImportBondLotsWaitForISIN books a lot whose terms the owner entered
// while the published data can't be read, and one of a series the data
// doesn't list an ISIN of yet, under their provisional ISIN, keyed by the
// series, so a later sync's registry ISIN re-keys them (D-214).
func TestImportBondLotsWaitForISIN(t *testing.T) {
	t.Parallel()
	today := mustDate("2026-10-29")
	tos := &connectorv1.BondLot{
		Series: "TOS0529", Quantity: "3", PurchaseDate: "2026-05-04", FirstPeriodRate: "0.0433", Margin: "0",
		EarlyRedemptionFee: &connectorv1.Money{Amount: "0.70", Currency: "PLN"},
	}
	tests := []struct {
		name string
		src  fakePublished
		lot  *connectorv1.BondLot
		want *connectorv1.Instrument
	}{
		{name: "the data can't be read", src: fakePublished{err: errOutage}, lot: edoLot(), want: bondInstrument("EDO0536")},
		{name: "the data lists no ISIN of the series", lot: tos, want: bondInstrument("TOS0529")},
		{name: "the data lists the series' ISIN", lot: edoLot(), want: &connectorv1.Instrument{Isin: registryEDO, Symbol: "EDO0536"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := &connector{published: tt.src, today: func() kernel.Date { return today }}
			resp, err := c.ImportBondLots(t.Context(), connect.NewRequest(&connectorv1.ImportBondLotsRequest{
				BatchId: "b-1", AccountId: "acc-bonds", Lots: []*connectorv1.BondLot{tt.lot},
			}))
			if err != nil {
				t.Fatalf("ImportBondLots: %v", err)
			}
			d := resp.Msg.GetDelivery()
			buy := d.GetTransactions()[1]
			if diff := cmp.Diff(tt.want, buy.GetPostings()[0].GetBook().GetInstrument(), protocmp.Transform()); diff != "" {
				t.Errorf("the buy's instrument (-want +got):\n%s", diff)
			}
			if got := buy.GetKey().GetExternalId(); got != "lot:"+tt.lot.GetSeries()+":2026-05-04:buy" {
				t.Errorf("the buy's key = %q, want it keyed by the series", got)
			}
			if diff := cmp.Diff(tt.want, d.GetBondTerms()[0].GetInstrument(), protocmp.Transform()); diff != "" {
				t.Errorf("the terms' instrument (-want +got):\n%s", diff)
			}
		})
	}
}

// served serves a connector whose today is
// 2026-10-29 and whose index readings start in September 2026, with the SDK
// as the plugin does, and returns a client that calls it as the core.
func served(t *testing.T, cpi treasurybonds.CPISource, rates treasurybonds.ReferenceRateSource) coreClient {
	t.Helper()
	today := mustDate("2026-10-29")
	c := &connector{
		coupons:   &treasurybonds.CouponSync{CPI: cpi, Rates: rates},
		indices:   &treasurybonds.IndexSync{CPI: cpi, Rates: rates, Start: mustDate("2026-09-01")},
		published: fakePublished{},
		today:     func() kernel.Date { return today },
	}
	server := openfief.NewConnectorServer("", c, fakeVerifier{})
	srv := httptest.NewUnstartedServer(server.Handler)
	srv.Config.Protocols = server.Protocols
	srv.Start()
	t.Cleanup(srv.Close)
	var p http.Protocols
	p.SetUnencryptedHTTP2(true)
	return coreClient{connectorv1connect.NewConnectorServiceClient(&http.Client{Transport: &http.Transport{Protocols: &p}}, srv.URL)}
}

// asCore returns msg as a request carrying the core's token.
func asCore[T any](msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer "+coreToken)
	return req
}

// edoLot is a synthetic lot of 40 EDO0536 bonds bought on 2026-05-04.
func edoLot() *connectorv1.BondLot {
	return &connectorv1.BondLot{
		Series: "EDO0536", Quantity: "40", PurchaseDate: "2026-05-04", FirstPeriodRate: "0.06", Margin: "0.02",
		EarlyRedemptionFee: &connectorv1.Money{Amount: "2.00", Currency: "PLN"},
	}
}

func TestImportBondLots(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	// Bought after go-live: a deposit and a buy on the purchase date (D-98).
	resp, err := client.ImportBondLots(t.Context(), asCore(&connectorv1.ImportBondLotsRequest{BatchId: "b-1", AccountId: "acc-bonds", GoLive: "2026-05-01", Lots: []*connectorv1.BondLot{edoLot()}}))
	if err != nil {
		t.Fatalf("ImportBondLots: %v", err)
	}
	edo := &connectorv1.Instrument{Isin: registryEDO, Symbol: "EDO0536"}
	pln := func(amount string) *connectorv1.Money { return &connectorv1.Money{Amount: amount, Currency: "PLN"} }
	cash := &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_CASH, Currency: "PLN"}
	key := func(id string) *connectorv1.TransactionKey {
		return &connectorv1.TransactionKey{Source: "treasury-bonds:acc-bonds", ExternalId: "lot:EDO0536:2026-05-04:" + id}
	}
	want := &connectorv1.Delivery{
		BatchId: "b-1", Institution: "pl-treasury-bonds",
		Transactions: []*connectorv1.Transaction{
			{
				Key: key("deposit"), AccountId: "acc-bonds", Kind: connectorv1.TransactionKind_TRANSACTION_KIND_DEPOSIT, Date: "2026-05-04",
				Description: "Cash for treasury bonds EDO0536",
				Postings: []*connectorv1.Posting{
					{Book: cash, Amount: pln("4000")},
					{Book: &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_EQUITY, Currency: "PLN"}, Amount: pln("-4000")},
				},
			},
			{
				Key: key("buy"), AccountId: "acc-bonds", Kind: connectorv1.TransactionKind_TRANSACTION_KIND_BUY, Date: "2026-05-04",
				Description: "Treasury bonds EDO0536",
				Postings: []*connectorv1.Posting{
					{Book: &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_HOLDING, Instrument: edo}, Amount: pln("4000"), Quantity: "40"},
					{Book: cash, Amount: pln("-4000")},
				},
			},
		},
		BondTerms: []*connectorv1.BondTerms{{
			Instrument: edo, FirstPeriodRate: "0.06", Margin: "0.02", EarlyRedemptionFee: pln("2"),
			FeeSource: connectorv1.BondFeeSource_BOND_FEE_SOURCE_ENTERED,
		}},
	}
	if diff := cmp.Diff(want, resp.Msg.GetDelivery(), protocmp.Transform()); diff != "" {
		t.Errorf("ImportBondLots delivery (-want +got):\n%s", diff)
	}
}

func TestImportBondLotsRefuses(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	with := func(change func(l *connectorv1.BondLot)) []*connectorv1.BondLot {
		l := edoLot()
		change(l)
		return []*connectorv1.BondLot{l}
	}
	tests := []struct {
		name   string
		goLive string
		lots   []*connectorv1.BondLot
		// want is part of the sentence the owner reads.
		want string
	}{
		{name: "a malformed go-live date", want: "Enter it as year-month-day", goLive: "1.6.2026", lots: []*connectorv1.BondLot{edoLot()}},
		{name: "an unknown bond type", want: "isn't a treasury bond series", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) { l.Series = "XYZ0536" })},
		{name: "a purchase date of another series", want: "can't have been bought on this date", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) { l.PurchaseDate = "2026-06-04" })},
		{name: "bought after today", want: "purchase date is in the future", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) { l.Series, l.PurchaseDate = "EDO1136", "2026-11-04" })},
		{name: "a fraction of a bond", want: "whole number above zero", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) { l.Quantity = "2.5" })},
		{name: "a margin without the rate", want: "The entry's details can't be read.", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) { l.FirstPeriodRate = "" })},
		{name: "a series not published", want: "data doesn't list this series", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) {
			l.Series, l.PurchaseDate, l.FirstPeriodRate, l.Margin = "COI0530", "2026-05-04", "", ""
		})},
		{name: "a rate that isn't a number", want: "Use digits with a point for decimals", goLive: "2026-06-01", lots: with(func(l *connectorv1.BondLot) { l.FirstPeriodRate = "6%" })},
		{name: "one series and day twice", want: "Enter them as one lot", goLive: "2026-06-01", lots: []*connectorv1.BondLot{edoLot(), edoLot()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := client.ImportBondLots(t.Context(), asCore(&connectorv1.ImportBondLotsRequest{BatchId: "b-1", AccountId: "acc-bonds", GoLive: tt.goLive, Lots: tt.lots}))
			if connect.CodeOf(err) != connect.CodeInvalidArgument || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("ImportBondLots = %v, want InvalidArgument with %q", err, tt.want)
			}
		})
	}
	if _, err := client.ImportBondLots(t.Context(), connect.NewRequest(&connectorv1.ImportBondLotsRequest{BatchId: "b-2"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("ImportBondLots without the core's token: %v, want Unauthenticated", err)
	}
	// D-118: the core names the account with the lots; the config names none.
	noAccount := &connectorv1.ImportBondLotsRequest{BatchId: "b-3", GoLive: "2026-06-01", Lots: []*connectorv1.BondLot{edoLot()}}
	if _, err := client.ImportBondLots(t.Context(), asCore(noAccount)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("ImportBondLots without an account: %v, want InvalidArgument", err)
	}
}

// heldRequest is a sync of two bound accounts (D-117): a taxable one live
// since 2025-06-01 with 10 COI1028 bonds bought on 2024-10-10 (first year
// 6.55%, margin 1.50%) and 5 EDO0536 bonds, which pay no coupons; an IKE
// one live since 2026-08-20 with 100 ROR0827 bonds bought that day (first
// month 4.25%, no margin); and one never seeded, whose single COI1028 bond
// was entered on its real purchase date (D-98) and whose payouts are paid
// out since 2026-01-01 (D-135).
func heldRequest(mode connectorv1.Mode) *connectorv1.SyncRequest {
	pln := func(amount string) *connectorv1.Money { return &connectorv1.Money{Amount: amount, Currency: "PLN"} }
	coi := bondInstrument("COI1028")
	edo := &connectorv1.Instrument{Isin: "PLEDO0536000", Symbol: "EDO0536"}
	ror := bondInstrument("ROR0827")
	return &connectorv1.SyncRequest{
		BatchId: "b-1", Mode: mode,
		Accounts: []*connectorv1.AccountHoldings{
			{
				AccountId: "acc-bonds", GoLive: "2025-06-01", TaxWrapper: "taxable",
				Holdings: []*connectorv1.Holding{{Instrument: coi, Quantity: "10"}, {Instrument: edo, Quantity: "5"}},
				Lots: []*connectorv1.OpenLot{
					{Instrument: coi, Quantity: "10", Opened: "2024-10-10", Cost: pln("1000"), Opening: true},
					{Instrument: edo, Quantity: "5", Opened: "2026-05-04", Cost: pln("500")},
				},
			},
			{
				AccountId: "acc-bonds-ike", GoLive: "2026-08-20", TaxWrapper: "ike",
				Lots: []*connectorv1.OpenLot{{Instrument: ror, Quantity: "100", Opened: "2026-08-20", Cost: pln("10000"), Opening: true}},
			},
			{
				AccountId: "acc-new", TaxWrapper: "taxable",
				BondPayout: connectorv1.BondPayout_BOND_PAYOUT_PAID_OUT, BondPayoutSince: "2026-01-01",
				BondPayoutEarlier: []*connectorv1.BondPayoutPeriod{{BondPayout: connectorv1.BondPayout_BOND_PAYOUT_CASH}},
				Lots:              []*connectorv1.OpenLot{{Instrument: coi, Quantity: "1", Opened: "2024-10-10", Cost: pln("100")}},
			},
		},
		BondTerms: []*connectorv1.BondTerms{
			{Instrument: coi, FirstPeriodRate: "0.0655", Margin: "0.015", EarlyRedemptionFee: pln("2.00")},
			{Instrument: edo, FirstPeriodRate: "0.06", Margin: "0.02", EarlyRedemptionFee: pln("2.00")},
			{Instrument: ror, FirstPeriodRate: "0.0425", Margin: "0", EarlyRedemptionFee: pln("0.50")},
		},
	}
}

// bondInstrument is the provisional instrument of series code, which
// versions before D-214 booked every series under and a series the
// published data lists no ISIN of yet is booked under; the zero instrument
// for a code that is no series.
func bondInstrument(code string) *connectorv1.Instrument {
	s, err := pl.ParseSeries(code)
	if err != nil {
		return &connectorv1.Instrument{}
	}
	in, err := treasurybonds.ProvisionalInstrument(s)
	if err != nil {
		return &connectorv1.Instrument{}
	}
	return &connectorv1.Instrument{Isin: in.ISIN.String(), Symbol: in.Symbol}
}

// couponLine is what TestSyncBooksCoupons compares of a delivered
// transaction: its account, key, date and postings by book kind.
type couponLine struct {
	Account, ID, Date string
	Postings          map[string]string
}

func TestSyncBooksCoupons(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	resp, err := client.Sync(t.Context(), asCore(heldRequest(connectorv1.Mode_MODE_TRANSACTIONS)))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	got := make([]couponLine, 0, len(resp.Msg.GetDelivery().GetTransactions()))
	for _, tx := range resp.Msg.GetDelivery().GetTransactions() {
		if tx.GetKind() != connectorv1.TransactionKind_TRANSACTION_KIND_INTEREST {
			t.Errorf("transaction %s is %v, want interest (D-101)", tx.GetKey().GetExternalId(), tx.GetKind())
		}
		line := couponLine{Account: tx.GetAccountId(), ID: tx.GetKey().GetSource() + " " + tx.GetKey().GetExternalId(), Date: tx.GetDate(), Postings: map[string]string{}}
		for _, p := range tx.GetPostings() {
			line.Postings[p.GetBook().GetKind().String()] = p.GetAmount().GetAmount()
		}
		got = append(got, line)
	}
	holding, cash, tax := "BOOK_KIND_HOLDING", "BOOK_KIND_CASH", "BOOK_KIND_WITHHOLDING_TAX"
	want := []couponLine{
		// Year 1 at 6.55%: 10 × 6.55 = 65.50, Belka 19% = 12.445 -> 12.45 withheld.
		{
			Account: "acc-bonds", ID: "treasury-bonds:acc-bonds lot:COI1028:2024-10-10:coupon:2025-10-10", Date: "2025-10-10",
			Postings: map[string]string{holding: "-65.5", tax: "12.45", cash: "53.05"},
		},
		// Year 2 at August 2025's CPI 2.9% + 1.50% = 4.40%: 44.00, tax 8.36.
		{
			Account: "acc-bonds", ID: "treasury-bonds:acc-bonds lot:COI1028:2024-10-10:coupon:2026-10-10", Date: "2026-10-10",
			Postings: map[string]string{holding: "-44", tax: "8.36", cash: "35.64"},
		},
		// Month 1 at 4.25%: 100 × 0.354 -> 0.35 a bond, no tax in IKE.
		{
			Account: "acc-bonds-ike", ID: "treasury-bonds:acc-bonds-ike lot:ROR0827:2026-08-20:coupon:2026-09-20", Date: "2026-09-20",
			Postings: map[string]string{holding: "-35", cash: "35"},
		},
		// Month 2 at the reference rate in force in mid-August 2026, 3.75%: 0.3125 -> 0.31 a bond.
		{
			Account: "acc-bonds-ike", ID: "treasury-bonds:acc-bonds-ike lot:ROR0827:2026-08-20:coupon:2026-10-20", Date: "2026-10-20",
			Postings: map[string]string{holding: "-31", cash: "31"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("coupons (-want +got):\n%s", diff)
	}
	if len(resp.Msg.GetDelivery().GetIndexReadings()) == 0 {
		t.Error("the sync with coupons delivered no index readings")
	}

	// Holdings that don't parse refuse the sync.
	bad := heldRequest(connectorv1.Mode_MODE_TRANSACTIONS)
	bad.Accounts[0].Lots[0].Opened = "10.10.2024"
	if _, err := client.Sync(t.Context(), asCore(bad)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("Sync with a malformed lot = %v, want InvalidArgument", err)
	}
}

// TestSyncBooksAccountsNeverSeeded checks the opening batch of an
// instance whose accounts hold lots on their real purchase dates.
func TestSyncBooksAccountsNeverSeeded(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	// An opening batch books the accounts never seeded, whose lots are on
	// their real purchase dates (D-98), from purchase on; the coupon that
	// fell due after the payout setting took effect is paid out (D-135), and
	// the one before it follows the cash setting in force then (D-162).
	opening, err := client.Sync(t.Context(), asCore(heldRequest(connectorv1.Mode_MODE_OPENING)))
	if err != nil {
		t.Fatalf("opening Sync: %v", err)
	}
	type line struct{ ID, Kind, Cash string }
	txs := opening.Msg.GetDelivery().GetTransactions()
	gotOpening := make([]line, 0, len(txs))
	for _, tx := range txs {
		l := line{ID: tx.GetKey().GetExternalId(), Kind: tx.GetKind().String()}
		for _, p := range tx.GetPostings() {
			if p.GetBook().GetKind() == connectorv1.BookKind_BOOK_KIND_CASH {
				l.Cash = p.GetAmount().GetAmount()
			}
		}
		gotOpening = append(gotOpening, l)
	}
	wantOpening := []line{
		{ID: "lot:COI1028:2024-10-10:coupon:2025-10-10", Kind: "TRANSACTION_KIND_INTEREST", Cash: "5.31"},
		{ID: "lot:COI1028:2024-10-10:coupon:2026-10-10", Kind: "TRANSACTION_KIND_INTEREST", Cash: "3.56"},
		{ID: "lot:COI1028:2024-10-10:coupon:2026-10-10:payout", Kind: "TRANSACTION_KIND_WITHDRAWAL", Cash: "-3.56"},
	}
	if diff := cmp.Diff(wantOpening, gotOpening); diff != "" {
		t.Errorf("opening sync (-want +got):\n%s", diff)
	}
}

// TestSyncFillsMissingTerms: a sync delivers the terms of each held series
// the core stores none of and the published data now lists, keyed by its
// registry ISIN when it is held under its provisional one (D-214), and
// nothing for a series whose terms are stored or that the data still
// doesn't list (D-97); a ministry outage delivers no terms and still syncs.
func TestSyncFillsMissingTerms(t *testing.T) {
	t.Parallel()
	req := heldRequest(connectorv1.Mode_MODE_TRANSACTIONS)
	edo := &connectorv1.Instrument{Isin: registryEDO, Symbol: "EDO0536"}
	req.BondTerms = slices.DeleteFunc(req.GetBondTerms(), func(b *connectorv1.BondTerms) bool { return b.GetInstrument().GetSymbol() == "EDO0536" })
	unlisted := bondInstrument("COI0530")
	req.Accounts[0].Holdings = append(req.Accounts[0].Holdings, &connectorv1.Holding{Instrument: unlisted, Quantity: "3"})
	resp, err := served(t, fakeCPI{}, fakeRates{}).Sync(t.Context(), asCore(req))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	want := []*connectorv1.BondTerms{{
		Instrument: edo, FirstPeriodRate: "0.0611", Margin: "0.0222", EarlyRedemptionFee: &connectorv1.Money{Amount: "3", Currency: "PLN"},
		FeeSource: connectorv1.BondFeeSource_BOND_FEE_SOURCE_TABLE,
		Attribution: &connectorv1.BondTermsAttribution{
			Publisher: "Ministerstwo Finansów", Dataset: "Dane dotyczące obligacji detalicznych", License: "CC BY 4.0",
			Url: "https://www.example.org/attachment/x", Made: "2026-10-26", Fetched: "2026-10-29T06:00:00Z",
			Processing: "read; the early-redemption fee is not in the data: OpenFief took it from its reviewed table of the issue letters",
		},
	}}
	if diff := cmp.Diff(want, resp.Msg.GetDelivery().GetBondTerms(), protocmp.Transform()); diff != "" {
		t.Errorf("Sync bond terms (-want +got):\n%s", diff)
	}

	down := &connector{
		coupons:   &treasurybonds.CouponSync{CPI: fakeCPI{}, Rates: fakeRates{}},
		indices:   &treasurybonds.IndexSync{CPI: fakeCPI{}, Rates: fakeRates{}, Start: mustDate("2026-09-01")},
		published: fakePublished{err: errOutage}, today: func() kernel.Date { return mustDate("2026-10-29") },
	}
	out, err := down.Sync(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("Sync with the ministry's data down: %v", err)
	}
	if got := out.Msg.GetDelivery(); len(got.GetBondTerms()) != 0 || len(got.GetIndexReadings()) == 0 {
		t.Errorf("Sync with the ministry's data down delivered %d terms and %d readings; want none and the readings",
			len(got.GetBondTerms()), len(got.GetIndexReadings()))
	}
}

// TestSyncDeliversRegistryISINs: a sync delivers the registry ISIN of each
// instrument the request names as provisional whose series the published
// data lists, and nothing for one it doesn't list yet or one that isn't
// under its series' provisional ISIN; a ministry outage delivers none and
// still syncs, and a malformed instrument is refused (D-214).
func TestSyncDeliversRegistryISINs(t *testing.T) {
	t.Parallel()
	req := heldRequest(connectorv1.Mode_MODE_TRANSACTIONS)
	other := &connectorv1.Instrument{Isin: bondInstrument("EDO0536").GetIsin(), Symbol: "TOS0529"}
	req.ProvisionalInstruments = []*connectorv1.Instrument{bondInstrument("EDO0536"), bondInstrument("TOS0529"), other}
	resp, err := served(t, fakeCPI{}, fakeRates{}).Sync(t.Context(), asCore(req))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	want := []*connectorv1.RegistryIsin{{Instrument: bondInstrument("EDO0536"), Isin: registryEDO}}
	if diff := cmp.Diff(want, resp.Msg.GetDelivery().GetRegistryIsins(), protocmp.Transform()); diff != "" {
		t.Errorf("Sync registry ISINs (-want +got):\n%s", diff)
	}

	down := &connector{
		coupons:   &treasurybonds.CouponSync{CPI: fakeCPI{}, Rates: fakeRates{}},
		indices:   &treasurybonds.IndexSync{CPI: fakeCPI{}, Rates: fakeRates{}, Start: mustDate("2026-09-01")},
		published: fakePublished{err: errOutage}, today: func() kernel.Date { return mustDate("2026-10-29") },
	}
	out, err := down.Sync(t.Context(), connect.NewRequest(req))
	if err != nil {
		t.Fatalf("Sync with the ministry's data down: %v", err)
	}
	if got := out.Msg.GetDelivery(); len(got.GetRegistryIsins()) != 0 || len(got.GetIndexReadings()) == 0 {
		t.Errorf("Sync with the ministry's data down delivered %d registry ISINs and %d readings; want none and the readings",
			len(got.GetRegistryIsins()), len(got.GetIndexReadings()))
	}
	req.ProvisionalInstruments = []*connectorv1.Instrument{{Isin: "not an ISIN", Symbol: "EDO0536"}}
	if _, err := down.Sync(t.Context(), connect.NewRequest(req)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("Sync with a malformed provisional instrument = %v, want InvalidArgument", err)
	}
}

// TestImportBondLotsPendingTerms books a lot that leaves every term to the
// connector, of a series the published data doesn't list yet, without
// terms, which a later sync fills in (D-97).
func TestImportBondLotsPendingTerms(t *testing.T) {
	t.Parallel()
	lot := &connectorv1.BondLot{Series: "COI0530", Quantity: "3", PurchaseDate: "2026-05-04"}
	resp, err := served(t, fakeCPI{}, fakeRates{}).ImportBondLots(t.Context(), asCore(&connectorv1.ImportBondLotsRequest{
		BatchId: "b-1", AccountId: "acc-bonds", Lots: []*connectorv1.BondLot{lot},
	}))
	if err != nil {
		t.Fatalf("ImportBondLots: %v", err)
	}
	if d := resp.Msg.GetDelivery(); len(d.GetTransactions()) != 2 || len(d.GetBondTerms()) != 0 {
		t.Errorf("ImportBondLots delivered %d transactions and %d terms; want the deposit and the buy, and no terms",
			len(d.GetTransactions()), len(d.GetBondTerms()))
	}
}

func TestSyncDeliversIndexReadings(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	resp, err := client.Sync(t.Context(), asCore(&connectorv1.SyncRequest{BatchId: "b-1", Mode: connectorv1.Mode_MODE_TRANSACTIONS}))
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	cpi, ref := connectorv1.Index_INDEX_CPI, connectorv1.Index_INDEX_REFERENCE_RATE
	// September's CPI is the last published. The reference rate's day for
	// September 2026 is 18 August, for October 17 September and for
	// November 19 October, all over; December's, 17 November, is not.
	want := &connectorv1.SyncResponse{
		Delivery: &connectorv1.Delivery{BatchId: "b-1", Institution: "pl-treasury-bonds", IndexReadings: []*connectorv1.IndexReading{
			{Index: cpi, Date: "2026-09-01", Value: "0.041"},
			{Index: ref, Date: "2026-09-01", Value: "0.0375"},
			{Index: ref, Date: "2026-10-01", Value: "0.0375"},
			{Index: ref, Date: "2026-11-01", Value: "0.0375"},
		}},
		Watermark: "cpi=2026-09;reference-rate=2026-11",
	}
	if diff := cmp.Diff(want, resp.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("Sync (-want +got):\n%s", diff)
	}
	resp, err = client.Sync(t.Context(), asCore(&connectorv1.SyncRequest{BatchId: "b-2", Mode: connectorv1.Mode_MODE_TRANSACTIONS, Watermark: want.GetWatermark()}))
	if err != nil {
		t.Fatalf("second Sync: %v", err)
	}
	again := &connectorv1.SyncResponse{
		Delivery:  &connectorv1.Delivery{BatchId: "b-2", Institution: "pl-treasury-bonds"},
		Watermark: "cpi=2026-09;reference-rate=2026-11",
	}
	if diff := cmp.Diff(again, resp.Msg, protocmp.Transform()); diff != "" {
		t.Errorf("second Sync (-want +got):\n%s", diff)
	}
}

// errOutage is a synthetic outage of GUS, NBP or the ministry's data.
var errOutage = errors.New("synthetic outage")

func TestSyncRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		cpi       fakeCPI
		rates     fakeRates
		watermark string
		asCore    bool
		want      connect.Code
	}{
		{name: "a watermark it never returned", watermark: "2026-10-28", asCore: true, want: connect.CodeInvalidArgument},
		{name: "GUS is down", cpi: fakeCPI{err: errOutage}, asCore: true, want: connect.CodeUnavailable},
		{name: "NBP is down", rates: fakeRates{err: errOutage}, asCore: true, want: connect.CodeUnavailable},
		{name: "not the core", want: connect.CodeUnauthenticated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			msg := &connectorv1.SyncRequest{BatchId: "b-1", Mode: connectorv1.Mode_MODE_TRANSACTIONS, Watermark: tt.watermark}
			req := connect.NewRequest(msg)
			if tt.asCore {
				req = asCore(msg)
			}
			_, err := served(t, tt.cpi, tt.rates).Sync(t.Context(), req)
			if got := connect.CodeOf(err); got != tt.want {
				t.Errorf("Sync = %v, want %s", err, tt.want)
			}
		})
	}
}

func TestImportBondLotsBeforeGoLiveAndDeleted(t *testing.T) {
	t.Parallel()
	client := served(t, fakeCPI{}, fakeRates{})
	lot := edoLot()
	lot.Purchase = connectorv1.BondPurchase_BOND_PURCHASE_EXCHANGE
	resp, err := client.ImportBondLots(t.Context(), asCore(&connectorv1.ImportBondLotsRequest{
		BatchId: "b-1", AccountId: "acc-bonds", GoLive: "2026-06-01", Lots: []*connectorv1.BondLot{lot},
		Deleted: []*connectorv1.BondLotKey{{Series: "EDO0536", PurchaseDate: "2026-05-10"}},
	}))
	if err != nil {
		t.Fatalf("ImportBondLots: %v", err)
	}
	edo := &connectorv1.Instrument{Isin: registryEDO, Symbol: "EDO0536"}
	pln := func(amount string) *connectorv1.Money { return &connectorv1.Money{Amount: amount, Currency: "PLN"} }
	key := func(id string) *connectorv1.TransactionKey {
		return &connectorv1.TransactionKey{Source: "treasury-bonds:acc-bonds", ExternalId: id}
	}
	// Bought before go-live by exchange at 99.90 PLN a bond: an opening lot on go-live (D-98, D-100); the
	// deleted lot of 2026-05-10, also before go-live, is a deletion of its opening lot.
	want := []*connectorv1.Transaction{
		{
			Key: key("lot:EDO0536:2026-05-04"), AccountId: "acc-bonds", Kind: connectorv1.TransactionKind_TRANSACTION_KIND_OPENING_LOT,
			Date: "2026-06-01", LotOpened: "2026-05-04", Description: "Treasury bonds EDO0536 bought before go-live",
			Postings: []*connectorv1.Posting{
				{Book: &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_HOLDING, Instrument: edo}, Amount: pln("3996"), Quantity: "40"},
				{Book: &connectorv1.Book{Kind: connectorv1.BookKind_BOOK_KIND_EQUITY, Currency: "PLN"}, Amount: pln("-3996")},
			},
		},
		{
			Key: key("lot:EDO0536:2026-05-10"), AccountId: "acc-bonds", Kind: connectorv1.TransactionKind_TRANSACTION_KIND_DELETION,
			Date: "2026-06-01", Description: "Deleted treasury bonds EDO0536",
		},
	}
	if diff := cmp.Diff(want, resp.Msg.GetDelivery().GetTransactions(), protocmp.Transform()); diff != "" {
		t.Errorf("ImportBondLots transactions (-want +got):\n%s", diff)
	}
}

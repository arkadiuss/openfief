package pl

import (
	"fmt"
	"strings"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// ErrInvalidTerms reports series terms that cannot be used, such as a
// negative or non-PLN early-redemption fee.
var ErrInvalidTerms error = &kernel.RefusalError{
	Text:   "invalid series terms",
	Public: "The bond's terms can't be right, so nothing was saved. The first-period rate and the early-redemption fee can't be below zero, and the fee is in PLN.",
}

// ErrNotPolishISIN reports bond series terms for an instrument whose ISIN
// isn't Polish: Polish retail treasury bonds have a PL ISIN (D-179).
var ErrNotPolishISIN error = &kernel.RefusalError{
	Text:   "bond series terms need a Polish (PL) ISIN",
	Public: "Only a Polish bond, with an ISIN that starts with PL, has series terms, so nothing was saved. Check the ISIN.",
}

// polishISINPrefix is the country code a Polish ISIN starts with.
const polishISINPrefix = "PL"

// CheckBondISIN returns nil when isin, a valid ISIN, is Polish, and an
// error wrapping ErrNotPolishISIN otherwise: only a PL ISIN takes bond
// series terms (D-179).
func CheckBondISIN(isin string) error {
	if !strings.HasPrefix(isin, polishISINPrefix) {
		return fmt.Errorf("%w: %q", ErrNotPolishISIN, isin)
	}
	return nil
}

// Nominal returns the face value of one retail treasury bond: 100 PLN.
func Nominal() kernel.Money {
	const nominalPLN = 100
	return kernel.NewMoney(kernel.NewDecimal(nominalPLN, 0), pln())
}

func pln() kernel.Currency {
	c, err := kernel.ParseCurrency("PLN")
	if err != nil {
		return kernel.Currency{}
	}
	return c
}

// Terms are what the issue letter of one series fixes. They change from
// issue to issue, so they are data supplied by the caller, never constants.
// Rates are yearly and written as fractions: 5.35% is 0.0535.
type Terms struct {
	Series Series
	// FirstPeriodRate is the fixed yearly rate of the first interest period;
	// for OTS and TOS it is the rate of the whole term.
	FirstPeriodRate kernel.Decimal
	// Margin is added to the period index from the second period on; it is
	// unused for fixed-rate types.
	Margin kernel.Decimal
	// EarlyRedemptionFee is the amount (b in the issue letters) deducted per
	// bond redeemed before maturity, in PLN. ValueLot applies its cap and its
	// waiver; OTS has none, since an early-redeemed OTS earns no interest.
	EarlyRedemptionFee kernel.Money
	// Attribution says where terms taken from the ministry's published data
	// came from (D-97); it is nil for terms the owner entered. It doesn't
	// change what the terms value.
	Attribution *Attribution
	// FeeSource says where EarlyRedemptionFee came from: the owner, the
	// reviewed fee table, or the table's latest fee carried forward until
	// the owner confirms it (D-97). It doesn't change what the terms value.
	FeeSource FeeSource
}

// Indices are the published readings that set the rates of interest periods
// after the first, keyed by period number (2, 3, ...). A reading is a yearly
// fraction: CPI of 104.9 (previous year = 100) is 0.049.
//
//   - Inflation-indexed types take CPI year on year "ogłaszanej przez Prezesa
//     Głównego Urzędu Statystycznego w miesiącu poprzedzającym pierwszy
//     miesiąc danego okresu odsetkowego" (issue letters of EDO, COI, ROS and
//     ROD, ust. 16 or 10, and Załącznik nr 1); CPIMonth names that reading.
//   - ROR and DOR take the NBP reference rate "obowiązującej w dziesiątym dniu
//     roboczym przed pierwszym dniem miesiąca kalendarzowego, w którym
//     rozpoczyna się okres odsetkowy" (ROR and DOR issue letters, ust. 16 and
//     Załącznik nr 1); ReferenceRateDay names that day and RateInForce
//     picks the rate in force on it.
//
// Sources: the issue letters linked from each series' offer page under
// https://www.obligacjeskarbowe.pl/oferta-obligacji/ (for example list
// emisyjny nr 99/2026 for EDO1036 and nr 95/2026 for ROR1027).
type Indices map[int]kernel.Decimal

// MissingIndexError reports an interest period whose index reading the
// caller did not supply.
type MissingIndexError struct {
	Series Series
	Period int
	Start  kernel.Date
}

func (e *MissingIndexError) Error() string {
	return fmt.Sprintf("no index reading for %s interest period %d starting %s", e.Series, e.Period, e.Start)
}

// PeriodRate returns the yearly rate of interest period n starting on start.
// Period 1 and every period of a fixed-rate type use FirstPeriodRate. Later
// periods use r = i + m (Załącznik nr 1 of the issue letters): the index
// reading i plus Margin m, where "w przypadku gdy i < 0 przyjmuje się że
// i = 0". The floor applies to CPI (EDO, COI, ROS, ROD) and to the NBP
// reference rate (ROR, DOR) alike, so the rate never falls below the margin.
func (t *Terms) PeriodRate(idx Indices, n int, start kernel.Date) (kernel.Decimal, error) {
	st, err := t.Series.Type.Structure()
	if err != nil {
		return kernel.Decimal{}, err
	}
	if n == 1 || st.Indexation == Fixed {
		return t.FirstPeriodRate, nil
	}
	reading, ok := idx[n]
	if !ok {
		return kernel.Decimal{}, &MissingIndexError{Series: t.Series, Period: n, Start: start}
	}
	if reading.Sign() < 0 {
		reading = kernel.Decimal{}
	}
	return reading.Add(t.Margin), nil
}

func (t *Terms) validate() error {
	if !t.EarlyRedemptionFee.Currency().Equal(pln()) || t.EarlyRedemptionFee.Sign() < 0 {
		return fmt.Errorf("%w: %s: early-redemption fee %s must be a PLN amount of zero or more", ErrInvalidTerms, t.Series, t.EarlyRedemptionFee)
	}
	if t.FirstPeriodRate.Sign() < 0 {
		return fmt.Errorf("%w: %s: negative first-period rate %s", ErrInvalidTerms, t.Series, t.FirstPeriodRate)
	}
	return nil
}

// ExchangePrice returns the price per bond of type t bought by exchange
// (zamiana) of maturing bonds: 99.90 PLN (D-100; "Cena zamiany jednej
// obligacji wynosi 99,90 zł", issue letters of ROR, DOR, TOS, COI, EDO, ROS
// and ROD), except OTS, whose letter sets 100.00 PLN. The discount below
// the nominal is taxed with the interest on redemption.
func ExchangePrice(t BondType) kernel.Money {
	if t == OTS {
		return Nominal()
	}
	const exchangeGrosze = 9990
	return kernel.NewMoney(kernel.NewDecimal(exchangeGrosze, -grosze), pln())
}

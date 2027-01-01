---
title: Treasury bonds
description: How OpenFief values Polish retail treasury bond lots from their series terms, index readings, early-redemption fee, Belka tax and tax wrapper, and how the Polish jurisdiction pack turns any holding, bond or cash into its gross, net and liquidation values.
covers:
  - internal/jurisdiction/pl/**
---

Polish retail treasury bonds (obligacje skarbowe) are not traded, so no market price exists for them. Their value on any day follows from the rules in each series' [issue letter](../glossary.md), and neither the registry nor the bank that sells them offers an API (R-5). Package `pl` computes that value as pure functions: a lot's gross accrued value, its interest and purchase discount, and the fee redeeming it today would charge. It is also the Polish [jurisdiction pack](../glossary.md) (D-70), which turns those parts, and any holding or cash, into the three values of D-77 in each [tax wrapper](../glossary.md); the [valuation](valuation.md) context stores all three.

## Concepts

### Bond types and series

Every bond has a nominal of 100 PLN. A [bond type](../glossary.md) is the product, named by three letters, and it fixes the term, the [interest period](../glossary.md), what sets the rate after the first period, and what happens to the interest:

| Bond type | Term | Interest period | Rate after the first period | Interest |
|---|---|---|---|---|
| OTS | 3 months | 3 months | Fixed | Paid at maturity only |
| ROR | 1 year | 1 month | NBP reference rate + margin | Coupon |
| DOR | 2 years | 1 month | NBP reference rate + margin | Coupon |
| TOS | 3 years | 1 year | Fixed | Capitalized |
| COI | 4 years | 1 year | CPI + margin | Coupon |
| EDO | 10 years | 1 year | CPI + margin | Capitalized |
| ROS | 6 years | 1 year | CPI + margin | Capitalized |
| ROD | 12 years | 1 year | CPI + margin | Capitalized |

ROS and ROD are family bonds. A [bond series](../glossary.md) code adds the maturity month and two-digit year to the type: EDO0536 is EDO maturing in May 2036. A series is sold during one calendar month, but each bond's term runs from its own purchase date. So a lot's purchase date plus the type's term must land in the series' month; if not, the lot was entered under the wrong series.

A bond is bought for cash at the nominal, or by exchange (zamiana) of maturing bonds at the series' [exchange price](../glossary.md), usually 99.90 PLN (100 PLN for OTS); `ExchangePrice` returns it per bond type. The discount below the nominal is taxed along with the interest. D-100 makes these the two ways an entered lot is bought.

### Series terms

Each issue letter fixes three numbers for its series: the first-period rate, the [margin](../glossary.md) and the [early-redemption fee](../glossary.md). They change from issue to issue, so they are [series terms](../glossary.md) supplied as data, never constants. Rates are yearly fractions: 5.35% is `0.0535`.

### Where series terms come from

D-97 has the treasury bond connector read the first-period rate and margin from the Ministry of Finance's published retail bond data, and the fee from a reviewed table, while the owner can override any series' terms and the latest entry wins. The package holds the pure parts:

- **Published rates.** `Published` is the ministry's spreadsheet as read: a `PublishedRates` per series (its first-period rate and margin, the margin zero for OTS and TOS) and the `Attribution` its licence asks for. The ministry publishes the spreadsheet on gov.pl and as dataset 805 on dane.gov.pl under CC BY 4.0, whose re-use terms ask that the ministry be named as the source with when the data was made and taken and how it was processed (R-27). So `Attribution` carries the publisher, the dataset, the licence, the file's address, the day made, the time taken and the processing, and `Attribution.Validate` refuses one that lacks any. `Published.RatesOf` finds a series, or fails with `ErrNotPublished`, such as for a series too new to be in the file. `Terms.Attribution` keeps it with terms read that way; terms the owner entered have none. Reading the file is the connector's `MinistryClient` ([Ingest](ingest.md#the-ministrys-retail-bond-data)); the connector never reads obligacjeskarbowe.pl, whose pages carry no grant of use (D-8).
- **The series' ISIN** (D-214). A series is identified by its [registry ISIN](../glossary.md), which the spreadsheet lists in its "Kod ISIN" column, a new series' sometimes before its rates: `Published.ISINs` holds a `PublishedISIN` per series and `Published.ISINOf` looks one up, failing with `ErrNotPublished` like `RatesOf` ([published.go](../../internal/jurisdiction/pl/published.go)). Until it is listed a series is held under its [provisional ISIN](../glossary.md), `PL`, the code, `00` and a check digit, which is also what versions before D-214 derived for every series: `ProvisionalPrefix` builds its first eleven characters, and `ProvisionalSeries` and `IsProvisional` tell one from a registry ISIN, whose national number never holds a series code ([isin.go](../../internal/jurisdiction/pl/isin.go)). The connector and the core both use them, so the core re-keys only a series under its own provisional ISIN ([Ingest](ingest.md#treasury-bond-lots)), and a held series still waiting for its ISIN or terms after seven days raises an attention item ([Attention](attention.md)).
- **The fee table.** The spreadsheet holds no early-redemption fee, so `EarlyRedemptionFees` is a checked-in table per bond type, each row a `FeeRow`: the type, the first day of the sale month from which its fee applies, the fee and the issue letter it was read from. Every series' issue letter of every type, from each type's first row through the sale month `FeesReviewedThrough` (November 2026), was read at the ministry's letter search on finanse.mf.gov.pl (R-28), and the fee changes where the table has a row:

| Bond type | Fee per bond | From the series sold in |
|---|---|---|
| OTS | none: an early redemption pays the nominal and no interest | October 2017 (OTS0118) |
| ROR | 0.50 PLN | June 2022 (ROR0623) |
| DOR | 0.70 PLN | June 2022 (DOR0624) |
| TOS | 0.70 PLN, then 1.00 PLN | August 2022 (TOS0825), September 2024 (TOS0927) |
| COI | 1.00 PLN, then 0.70 PLN, then 2.00 PLN | January 2014 (COI0118), April 2015 (COI0419), September 2024 (COI0928) |
| EDO | 2.00 PLN, then 3.00 PLN | January 2014 (EDO0124), September 2024 (EDO0934) |
| ROS | 0.70 PLN, then 2.00 PLN | October 2016 (ROS1022), September 2024 (ROS0930) |
| ROD | 2.00 PLN, then 3.00 PLN | October 2016 (ROD1028), September 2024 (ROD0936) |

`SaleMonth` is a series' sale month, its maturity month less its type's term, and `EarlyRedemptionFee` the fee of the latest row of its type on or before it, as a `TableFee`: the fee, where it came from (`FeeSource`) and the row, which names its letter. The table has no hard end:

- **Within the reviewed months**, the fee is the table's own, `FeeFromTable`.
- **After `FeesReviewedThrough`**, no letter was read yet, so the type's latest reviewed fee is carried forward as `FeeAssumed`. Every held series with an assumed fee raises one [attention item](attention.md), `bond-fee-assumed`, whose detail `AssumedFeeDetail` writes, such as "confirm the early-redemption fee for EDO1137: 3.00 PLN assumed from the latest reviewed letter, list emisyjny nr 96/2024 (EDO0934)"; `FeesToConfirm` picks those series. The owner confirming the fee (`Terms.ConfirmFee`) or entering another (`Terms.OverrideFee`) makes it the owner's, `FeeEntered`, which clears the item.
- **Before a type's first row** (a series that matured, or nearly, before the table was written) it still fails with `ErrNoReviewedFee`: there is no fee to carry back, so the owner enters it.

`Terms.FeeSource` keeps where a stored fee came from (`ParseFeeSource` reads it back); like the attribution, it doesn't change what the terms value. Every release re-reviews the table against the letters of the series sold since ([sdlc.md](../dev/sdlc.md#releases)).
- **Overrides.** Terms the owner enters with a lot win over what the connector reads, and the core keeps one set of terms per series, replaced by the latest delivered, so the latest entry wins ([Ingest](ingest.md#treasury-bond-lots)).

### Interest periods and indexation

Interest periods count from the purchase date: a bond bought on 15 March has yearly periods starting each 15 March. Month steps land on the same day of the month, or on the last day of a shorter month, and always count from the purchase date itself. A bond bought on the 31st therefore returns to the 31st after February; this is the schedule the ROR issue letter prints. The other way round, `PurchaseDates` returns the days bonds with a given maturity date can have been bought: one, or several at the end of a maturity month shorter than the sale month.

The first period pays the first-period rate, and fixed-rate types (OTS, TOS) keep it for the whole term. Later periods pay the [period index](../glossary.md) reading plus the margin, with a negative reading counted as zero, so the rate never drops below the margin:

- **Inflation-indexed** (COI, EDO, ROS, ROD): the reading is [CPI](../glossary.md) year on year, as announced by [GUS](../glossary.md) in the month before the period's first month. GUS announces a month's CPI in the following month, so a period starting in March takes January's CPI. If that reading shows prices 5% higher than a year before, the period pays 5% plus the margin: the rate follows past inflation, a little late, plus a fixed extra.
- **ROR and DOR**: the reading is the [NBP reference rate](../glossary.md) in force on the tenth [business day](../glossary.md) before the first day of the calendar month in which the period starts.

A reading is a yearly fraction too: a CPI of 104.9 (previous year = 100) is `0.049`.

### Business days and the reference-rate day

The issue letters count business days (dni robocze) without Saturdays (ROR1027 letter, ust. 29) and without statutory days off work (ust. 33). Those are Sundays and the holidays art. 1 of the act on days off work lists: 1 and 6 January, Easter Sunday and Monday, 1 and 3 May, Pentecost Sunday, Corpus Christi, 15 August, 1 and 11 November, and 24 to 26 December. Easter and the days counted from it move every year; 6 January is a day off from 2011 and 24 December from 2025, so the calendar depends on the year. `IsBusinessDay` models the act from 1991 and fails with `ErrOutsideCalendar` before that. A day off the Prime Minister may declare during an epidemic (art. 1a) is not modeled, since none has been declared.

`ReferenceRateDay(year, month)` counts ten business days back from the month's first day, so the first counted is the last business day of the month before. For January 2026 it skips 24, 25 and 26 December and lands on 15 December 2025; for July 2025 it skips Corpus Christi (19 June) and lands on 16 June. `RateInForce` then picks, from the NBP's list of rate changes (`RateChange`, each with the day it takes effect), the latest one in force on that day, the day of a change included.

### Capitalized interest and coupons

A capitalized type (TOS, EDO, ROS, ROD) adds each period's interest to the base of the next, so interest compounds and all of it is paid at redemption. A coupon type (ROR, DOR, COI) pays each period's interest out at the period's end, so its value counts only the current period's interest. OTS pays a fixed interest at maturity and none on early redemption, which returns the nominal.

### Early-redemption fee

Redeeming before maturity costs the series' fee per bond. It is capped at the bond's accrued interest, so the fee never cuts into the nominal, except for coupon types after their first period, where the full fee applies even if it does. There is no fee at or after maturity, and none on a withdrawal from IKE or IKZE; a taxable account and OKI pay it, since the letters waive it for IKE and IKZE only. OTS has no fee, since early redemption already forfeits its interest.

### Belka tax

[Belka tax](../glossary.md) is Poland's flat 19% tax on capital income. For bonds it is withheld from the interest and the purchase discount (art. 30a of the personal income tax act). On an early redemption its base is interest minus the fee plus the discount, and a base of zero or less is not taxed. The tax ordinance (art. 63 § 1a) says to round such tax up to whole grosze, but the issuer's worked examples round half up. OpenFief follows the examples (D-37).

### Tax wrappers

The [tax wrapper](../glossary.md) is the tax regime of an account (D-76). The owner sets it when creating the account, from the pack's four:

| Wrapper | Key | Early-redemption fee | Belka tax inside | At the planned exit | Before it |
|---|---|---|---|---|---|
| Standard taxable account | `taxable` | Charged | Withheld | Belka tax on interest and discount, or on a sale's gain | The same, after the fee or sale cost |
| IKE | `ike` | Not charged on a withdrawal | None | Nothing: exempt once the withdrawal conditions are met (art. 21 ust. 1 pkt 58 of the PIT act) | A return (zwrot) is taxed at 19% on its gain |
| IKZE | `ikze` | Not charged on a withdrawal | None | 10% of the whole amount withdrawn (art. 30 ust. 1 pkt 13) | The whole amount at the owner's [marginal rate](../glossary.md) (D-78) |
| OKI (osobiste konto inwestycyjne) | `oki` | Charged | None (D-76) | Nothing; a yearly tax on the balance above the act's limit instead | The fee or sale cost only |

An account with no recorded wrapper is taxable, the pack's default. The `IKE` doc comment notes that the issue letters offer only ROR, DOR, TOS, COI and EDO for IKE and IKZE, but nothing checks a lot's bond type against its wrapper.

### Gross, net and liquidation

D-77 gives every holding three values, and the pack computes them per kind of product and wrapper:

- **Gross**, before any tax or fee: a lot's gross accrued value, a listed holding's market value, cash itself.
- **Net**, what the owner keeps at the planned exit (maturity, or a withdrawal once the wrapper's conditions are met), after the taxes due then and without early-exit fees.
- **Liquidation**, the cash in hand if it were sold or redeemed and withdrawn today, after every tax and fee due today.

The issuer's worked examples count interest to the fifth business day after the redemption order; `ValueLot` counts it to the date it is given. A taxable lot's liquidation value is what an early redemption pays.

### OKI's yearly tax

Inside OKI no Belka tax is due; instead, the act on OKI, in force from 2027-01-01, levies a yearly tax on asset value, summed across all of the owner's OKI accounts (D-76, D-127). `OKIAct` holds the act as data: its in-force date, its rates and exempt amounts, later years' as the finance minister announced them (D-145). A treasury savings bond is a savings asset for its exemptions, as is PLN cash on an OKI treasury bond account or bank account; the owner sets the account's form when creating it (D-147). [Valuation](valuation.md#okis-yearly-tax) describes the tax ([oki.go](../../internal/jurisdiction/pl/oki.go)) and how totals count each wrapper's tax on the whole ([totals.go](../../internal/jurisdiction/pl/totals.go), D-128).

## How it works

| File | Contents |
|---|---|
| [series.go](../../internal/jurisdiction/pl/series.go) | `BondType` and its `Structure` (term, period, `Indexation`, `Payout`); `Series` and `ParseSeries` |
| [terms.go](../../internal/jurisdiction/pl/terms.go) | `Nominal`, `ExchangePrice`, `Terms` with its `Attribution`, `Indices`, `Terms.PeriodRate`, `MissingIndexError`, `CheckBondISIN` (series terms need a Polish ISIN, D-179) |
| [published.go](../../internal/jurisdiction/pl/published.go) | `Attribution` and `Attribution.Validate`, `PublishedRates`, `Published`, `Published.RatesOf`, `ErrNotPublished` (D-97) |
| [fees.go](../../internal/jurisdiction/pl/fees.go) | `FeeRow`, `EarlyRedemptionFees`, `FeesReviewedThrough`, `SaleMonth`, `EarlyRedemptionFee` and its `TableFee`, `FeeSource` and `ParseFeeSource`, `AssumedFeeDetail`, `FeesToConfirm`, `Terms.ConfirmFee`, `Terms.OverrideFee`, `ErrNoReviewedFee`, `ErrFeeNotAssumed` (D-97) |
| [calendar.go](../../internal/jurisdiction/pl/calendar.go) | `Maturity`, `PurchaseDates`, `PeriodStart`, `CPIMonth` |
| [businessday.go](../../internal/jurisdiction/pl/businessday.go) | `IsBusinessDay`, `ReferenceRateDay`, `RateChange`, `RateInForce`, `FirstCalendarYear`, `ErrOutsideCalendar` |
| [value.go](../../internal/jurisdiction/pl/value.go) | `Purchase`, `LotValue`, `ValueLot` |
| [coupon.go](../../internal/jurisdiction/pl/coupon.go) | `CouponDates`, `Terms.Coupon`, `CouponPayment` |
| [tax.go](../../internal/jurisdiction/pl/tax.go) | `TaxWrapper`, `TaxWrappers`, `ParseTaxWrapper`, `BelkaRate`, `BelkaTax`, `TaxRateCutoff` |
| [pack.go](../../internal/jurisdiction/pl/pack.go) | `Pack` (the `jurisdiction.Pack`), `NewPack`, `RulesVersion`, `IKZEExitRate` |
| [oki.go](../../internal/jurisdiction/pl/oki.go), [okiratio.go](../../internal/jurisdiction/pl/okiratio.go), [totals.go](../../internal/jurisdiction/pl/totals.go) | `OKIAct` with the minister's announcements and `OKIAct.Check`, `CurrentOKIAct`, the exemption classes, the account forms and `YearlyTax` with its exact averages (D-127, D-132, D-144..D-147); `Totals`, `TaxesAbovePaidIn` and `PIT38Tax` (D-128, D-149) |

The package imports nothing from OpenFief but `kernel` and the pack contract in `internal/jurisdiction` ([Valuation](valuation.md#the-jurisdiction-pack)), does no I/O and reads no clock; lint enforces that for domain packages. [doc.go](../../internal/jurisdiction/pl/doc.go) lists the issue letters, interest tables and statute articles the doc comments cite.

`ValueLot(terms, idx, quantity, purchase, wrapper, on)` values a whole lot:

```mermaid
flowchart TD
  start["ValueLot(terms, idx, quantity, purchase, wrapper, on)"] --> val["Terms.validate, validateLot"]
  val -- "bad fee, rate, quantity or price" --> e1["ErrInvalidTerms, ErrInvalidQuantity, ErrInvalidPrice"]
  val --> mat["Maturity(series, purchase.Date)"]
  mat -- "not in the series' month" --> e2["ErrSeriesMismatch"]
  mat --> before{"on before purchase?"}
  before -- yes --> e3["ErrBeforePurchase"]
  before -- no --> after{"on at or after maturity?"}
  after -- yes --> clamp["on = maturity, Matured = true"]
  after -- no --> acc
  clamp --> acc["accrue: value of one bond on 'on',<br/>rounded half up to grosze once"]
  acc --> feeq{"not matured and wrapper<br/>is Taxable or OKI?"}
  feeq -- yes --> fee["cappedFee: fee per bond,<br/>at most the accrued interest unless<br/>a coupon type after period 1"]
  feeq -- no --> nofee["fee = 0"]
  fee --> lot
  feeq -- "another wrapper" --> e4["ErrUnknownTaxWrapper"]
  nofee --> lot["per-bond value, interest and fee<br/>times quantity, discount = 100 - purchase price"]
  lot --> out["LotValue: Gross, Interest, Discount, Fee, Matured"]
```

Inside `accrue`, a capitalized bond's value before the fee follows the issue letters' early-redemption formula, N × (1 + r1) × … × (1 + r(k-1)) × (1 + rk × ak / ACT), where ak counts days from the start of period k (included) to the date (excluded) and ACT is the period's actual days. A coupon bond counts only the last factor's interest. The loop walks the periods from the first:

```mermaid
flowchart TD
  ots{"Payout is AtMaturity<br/>and not matured?"} -- "yes: OTS redeemed early" --> nom["value = 100, interest = 0"]
  ots -- no --> p["period n = 1"]
  p --> span["start = PeriodStart(n), end = PeriodStart(n+1)"]
  span --> rate{"n = 1 or Indexation is Fixed?"}
  rate -- yes --> r1["rate = FirstPeriodRate"]
  rate -- no --> r2["rate = max(idx[n], 0) + Margin<br/>MissingIndexError if idx has no n"]
  r1 --> done{"on at or after end,<br/>and n is not the last period?"}
  r2 --> done
  done -- "yes: period completed" --> grow["growth = growth × (1 + rate × months / 12)"]
  grow --> next["n = n + 1"] --> span
  done -- "no: the date's period" --> pay{"Payout"}
  pay -- Coupon --> cp["value = 100 + round(100 × rate × months / 12 × a / ACT)"]
  pay -- "Capitalized, or OTS at maturity" --> cap["value = round(growth × (1 + rate × months / 12 × a / ACT))"]
```

Here `months` is the period length (1, 3 or 12) and `a` is the days from the period's start to the date. All arithmetic is exact decimal until the single `Quo` that rounds half up to grosze; the lot amounts are the per-bond amounts times the quantity. Taxes, by contrast, are computed once on the lot's total, by the pack. On the day a coupon is paid, a coupon type has started a new period, so its accrued interest is zero.

`ValueLot` needs an index reading for every period up to the one the date falls in, coupon types included: their earlier periods were paid out and don't change the value, but without a reading `PeriodRate` still fails with `MissingIndexError`. `ValueLot` takes readings by period number. In a revaluation, [`valuation.LotIndices`](valuation.md#valuing-one-holding) picks them from the stored monthly readings: the CPI of `CPIMonth(start)` for inflation-indexed types, and for ROR and DOR the reference-rate reading recorded for the month the period starts. Which rate that is, the one in force on the tenth business day before the month, is picked when the reading is recorded, with `ReferenceRateDay` and `RateInForce`: the pl-treasury-bonds connector fetches GUS's CPI and NBP's reference rate changes and delivers one reading per month ([Plugins](plugins.md#first-party-plugins)). A missing reading makes the holding's stored row a gap (`index_reading`), not an error.

A synthetic EDO0334 lot shows the periods and a value on a date:

```mermaid
flowchart LR
  buy(["bought 2024-03-15"]) --> p1["period 1<br/>FirstPeriodRate 6%"]
  p1 --> p2["period 2 from 2025-03-15<br/>CPI of January 2025 + margin 2%"]
  p2 --> p3["period 3 from 2026-03-15<br/>CPI of January 2026 + margin 2%"]
  p3 --> more["periods 4 to 10"] --> mat(["matures 2034-03-15"])
  on(["valued 2024-09-15:<br/>a = 184 of ACT = 365"]) -.-> p1
```

### Coupons

D-117 has the pl-treasury-bonds connector book each coupon of an entered lot with the pack's rules, so the core holds no bond logic. `CouponDates(series, purchased)` returns the day each coupon falls due: the first day of every interest period after the first, so one per period but the last, whose interest is paid with the redemption at maturity. Capitalized types and OTS have none. `Terms.Coupon(idx, purchased, n)` returns what one bond is paid for period n: the nominal times the period's rate (`Terms.PeriodRate`, the index reading floored at zero plus the margin after the first period) times its months over twelve, rounded half up to grosze once per bond, as `ValueLot` counts a whole period: 100 × r for COI, 100 × r / 12 for ROR and DOR. A later period without its reading fails with `MissingIndexError`. The connector multiplies by the lot's bonds and withholds `BelkaTax` for the account's wrapper ([Ingest](ingest.md#what-a-sync-tells-a-bound-connector)). At maturity (`Maturity`) the connector books the lot as a redemption at the value `ValueLot` gives it on that day, which includes the last period's interest, and withholds `BelkaTax` on its interest plus its purchase discount (D-100, D-135).

### The pack's values

`Pack` implements `jurisdiction.Pack` for Poland: `ReportingCurrency` PLN (D-62), `NumberFormat` space-comma, `5 000,00 PLN` (D-113), `Wrappers` the four keys with `taxable` first, `TaxRateDate` is `TaxRateCutoff` (D-20), and `Version` is `pl/` with `RulesVersion` (3 since D-150 put buy fees in the tax cost), which valuation records to revalue everything when the rules change. Three functions compute the values, every amount in PLN, every tax rounded half up to whole grosze and zero on a base that is not positive (`taxAt`, D-37's rounding):

```mermaid
flowchart TD
  w{"wrapper"} -- taxable --> t["net = gross - 19% of income<br/>liquidation = cash today - 19% of (cash today's gain)"]
  w -- ike --> i["net = gross<br/>liquidation as taxable"]
  w -- ikze --> z["net = gross - 10% of gross<br/>liquidation = cash today - marginal rate of it,<br/>or LiquidationUnknown without the rate"]
  w -- oki --> o["net = gross<br/>liquidation = cash today"]
```

| Function | Gross | Income taxed | Cash today |
|---|---|---|---|
| `ValueAccrued` (bond lots) | `LotValue.Gross` | interest + discount; minus the fee if redeemed today | gross - `LotValue.Fee` |
| `ValueListed` (priced at market) | market value | value - tax cost basis (the lots' cost at the NBP rate before purchase) | value - sale cost (the fee rule, [Valuation](valuation.md#the-jurisdiction-pack)) |
| `ValueCash` | the amount | nothing | the amount |

So cash is taxed only in IKZE, where any withdrawal is. Each holding's values carry its own tax as if it alone were sold; a total counts the tax on the whole instead (`Totals`, D-128): losses offset gains across taxable accounts as PIT-38 counts them, and IKE's return is taxed on the account's proceeds above what was paid in ([Valuation](valuation.md#taxes-on-totals)). `YearlyTax(oki, year, accounts)` computes OKI's tax on asset value (D-127, [Valuation](valuation.md#okis-yearly-tax)); any other wrapper is `jurisdiction.ErrNoYearlyTax`.

Worked example, from the synthetic cases in [value_test.go](../../internal/jurisdiction/pl/value_test.go) and [pack_test.go](../../internal/jurisdiction/pl/pack_test.go): 10 bonds of EDO0334, first-period rate 6%, margin 2%, fee 2.00 PLN, valued on 2024-09-15.

1. One bond: 100 × (1 + 0.06 × 184 / 365) = 103.0246…, rounded half up to 103.02 PLN.
2. The lot: gross 1030.20 PLN, of which 30.20 PLN is interest.
3. Fee in a taxable account: 2.00 PLN is less than the bond's 3.02 PLN of interest, so it isn't capped: 20.00 PLN for the lot.
4. Net in a taxable account: 1030.20 − 19% × 30.20 (5.738, half up 5.74) = 1024.46 PLN.
5. Liquidation in a taxable account: 1030.20 − 20.00 − 19% × (30.20 − 20.00) (1.938, half up 1.94) = 1008.26 PLN.

In IKE the lot nets 1030.20 and liquidates at 1024.46 PLN (no fee, Belka tax on a return); in IKZE it nets 927.18 PLN (10% of 1030.20 is 103.02), and liquidates at 906.58 PLN at a 12% marginal rate, or not at all until the owner sets one; in OKI it nets 1030.20 and liquidates at 1010.20 PLN, the fee only. Bought by exchange at 99.90 PLN, the 1.00 PLN discount is income too: taxable net 1024.27, liquidation 1008.07 PLN. A year later, with a period-2 CPI reading of `0.049`, one bond is worth 100 × 1.06 × (1 + 0.069 × 184 / 365) = 109.69 PLN gross.

## Decisions

- **D-97**: series rates from the ministry's published data with its attribution (`Published`, `Attribution`), fees from the reviewed table of the issue letters (`EarlyRedemptionFees`), the owner's terms override and the latest entry wins. Read as: past the month the table was reviewed through, the type's latest reviewed fee is carried forward as assumed and the owner is asked to confirm it; before a type's first row the owner enters the fee; each release re-reviews the table.
- **D-9**: manual bond lots, valuation computed. `ValueLot` needs more than D-9's series, quantity and purchase date. In a revaluation the purchase date is the lot's open date and the price per bond its cost over its quantity; the series terms (per ISIN), the index readings and the account's tax wrapper are recorded separately. The owner enters a lot with its series' terms in the built-in UI, and the pl-treasury-bonds connector delivers both ([Ingest](ingest.md#treasury-bond-lots)); the lot's rules reuse `ValueLot`: a lot is accepted only if it can be valued on its purchase date.
- **D-20**: Polish tax uses NBP rates, from the day before (`TaxRateCutoff`, the pack's `TaxRateDate`); the cost basis of a listed holding converts at it.
- **D-70**: `Pack` is the Polish jurisdiction pack, pure functions behind `jurisdiction.Pack`. Bond accrual (`ValueLot`) stays a Polish function that valuation calls directly, since only Polish bonds have series terms; the pack turns its parts into values.
- **D-76**, **D-127**: the four wrappers, no Belka tax inside OKI, and OKI's yearly tax per the act in force from 2027-01-01 ([Valuation](valuation.md#okis-yearly-tax)).
- **D-77**, **D-128**: gross, net and liquidation per product kind and wrapper, as tabled above: each holding with its own tax as if it alone were sold, IKE's exit untaxed and its return taxed on the gain, IKZE's 10% exit tax, rounding half up; totals count the tax on the whole.
- **D-78**: an IKZE's liquidation value is `LiquidationUnknown` until the owner's marginal rate is set; a sale's cost comes from the account's fee rule, which valuation applies.
- **D-101**, **D-117**: coupons of COI, ROR and DOR lots are booked as interest from `CouponDates` and `Terms.Coupon`.
- **D-135**: a lot that reached maturity is booked as a redemption at its `ValueLot` value on its maturity date, with Belka tax on its interest and discount; the last period's interest comes with it.
- **D-100**: an entered lot is bought for cash at `Nominal` or by exchange at `ExchangePrice`; its 0.10 PLN discount per bond is the `LotValue.Discount` the pack taxes with the interest at the planned exit and on redemption today. OTS keeps its letter's 100.00 PLN exchange price, so an OTS exchange has no discount.
- **D-179**: series terms are only for a Polish (`PL`) ISIN (`CheckBondISIN`); ingest refuses a connector's terms for any other, and valuation refuses to record them. Only a connector whose signed manifest declares `bondTerms` and whose grant approves it delivers them; the pl-treasury-bonds plugin does.
- **D-186**: the CPI and NBP reference rate readings the terms depend on are stored only from a connector whose signed manifest declares `indexReadings` and whose grant approves it, each with the instance that delivered it; the pl-treasury-bonds plugin declares it. The demo records its synthetic CPI with the pl-treasury-bonds instance as source, as it does its terms.
- **D-37**: issuer tables and examples over the letter. Implemented as decided: the TOS base isn't rounded between years, and Belka tax rounds half up.
- **D-62**, **D-113**: the pack's defaults are PLN and the space-comma number format. The Polish pack may assume PLN for tax; `Nominal()`, all bond amounts and every value the pack computes are PLN, and it refuses another currency (`ErrNotPLN`). Each of the pack's errors has a [text for the owner](kernel.md#what-the-owner-reads-of-an-error).

## Verification

| Behavior | Tests | kibi |
|---|---|---|
| The exchange price per bond type | `TestExchangePrice` in [terms_test.go](../../internal/jurisdiction/pl/terms_test.go) | REQ-ingest-bond-lot-purchase-kinds, TEST-pl-terms |
| Series codes parse; each type's structure | `TestParseSeries`, `TestBondTypeStructure` in [series_test.go](../../internal/jurisdiction/pl/series_test.go) | REQ-pl-series-code, SCEN-pl-series-code, TEST-pl-series |
| A provisional ISIN is "PL", the series code, "00" and a check digit, told apart from a registry ISIN; the published data's registry ISIN of a series, before its rates too (D-214) | `TestProvisionalPrefix`, `TestProvisionalSeries`, `TestPublishedISINOf` in [isin_test.go](../../internal/jurisdiction/pl/isin_test.go) | REQ-treasurybonds-provisional-isin, REQ-treasurybonds-reads-registry-isin, TEST-pl-isin |
| Maturity, and the purchase dates that lead to one; a lot under the wrong series fails | `TestMaturity`, `TestPurchaseDates` in [calendar_test.go](../../internal/jurisdiction/pl/calendar_test.go), `TestValueLotRejectsBadInput` | REQ-pl-series-code, SCEN-pl-series-code, TEST-pl-calendar, TEST-pl-value |
| Period dates from the purchase date, including rows of the ROR1027 issue letter | `TestPeriodStart` | REQ-pl-bond-accrual, SCEN-pl-bond-accrual, TEST-pl-calendar |
| CPI month two months before the period | `TestCPIMonth` | REQ-pl-cpi-indexation, SCEN-pl-cpi-indexation, TEST-pl-calendar |
| Business days skip Saturdays, Sundays and each year's statutory holidays; the reference rate is the one in force on the tenth business day before the month | `TestIsBusinessDay`, `TestReferenceRateDay`, `TestRateInForce` in [businessday_test.go](../../internal/jurisdiction/pl/businessday_test.go) | REQ-pl-reference-rate-day, SCEN-pl-reference-rate-day, TEST-pl-businessday |
| Index plus margin, negative readings floored, missing readings fail | `TestPeriodRate`, `TestPeriodRateNeedsTheIndexReading` in [terms_test.go](../../internal/jurisdiction/pl/terms_test.go) | REQ-pl-cpi-indexation, SCEN-pl-cpi-indexation, TEST-pl-terms |
| Lot values: accrual, fee cap per wrapper, discount, maturity; a taxable lot's liquidation value | `TestValueLot`, `TestValueLotRejectsBadInput` | REQ-pl-bond-accrual, REQ-pl-early-redemption-fee-by-wrapper, SCEN-pl-early-redemption-fee-by-wrapper, TEST-pl-value |
| Gross, net and liquidation of a listed holding, a bond lot and cash in each wrapper; IKZE without the owner's rate; values never above gross (seeded property test); the pack's defaults | `TestPackDefaults`, `TestValueListed`, `TestValueAccrued`, `TestValueCash`, `TestValuesProperties` in [pack_test.go](../../internal/jurisdiction/pl/pack_test.go) | REQ-pl-values-per-wrapper, SCEN-pl-values-per-wrapper, REQ-pl-tax-wrappers, REQ-pl-oki-no-belka-tax, REQ-pl-ikze-early-withdrawal-tax, REQ-pl-ikze-liquidation-missing, REQ-jurisdiction-pl-number-format, TEST-pl-pack |
| OKI's yearly tax and the totals' taxes ([Valuation](valuation.md#verification)) | `TestOKIYearlyTax` in [oki_test.go](../../internal/jurisdiction/pl/oki_test.go), `TestTotals` in [totals_test.go](../../internal/jurisdiction/pl/totals_test.go) | REQ-pl-oki-tax-base-average-value, REQ-pl-totals-tax-pit38, TEST-pl-oki, TEST-pl-totals |
| Matches the issuer's daily interest tables | `TestValueLotMatchesInterestTables` in [official_test.go](../../internal/jurisdiction/pl/official_test.go) | REQ-decision-d37-1-follow-issuer-tables, REQ-decision-d37-2-tos-base-unrounded, TEST-pl-official |
| The published data: a series' rates or `ErrNotPublished`; an attribution lacking any part the licence asks for is refused | `TestPublishedRatesOf`, `TestAttributionValidate` in [published_test.go](../../internal/jurisdiction/pl/published_test.go) | REQ-pl-published-series-rates, SCEN-pl-published-series-rates, TEST-pl-published |
| The fee table: each type's fee by sale month on both sides of every change, the latest carried forward as assumed after the reviewed month, none before a type's first row; the table's shape | `TestSaleMonth`, `TestEarlyRedemptionFee`, `TestEarlyRedemptionFeesTable`, `TestParseFeeSource` in [fees_test.go](../../internal/jurisdiction/pl/fees_test.go) | REQ-treasurybonds-fees-from-reviewed-table, REQ-pl-fee-carried-forward-assumed, SCEN-pl-fee-carried-forward-assumed, TEST-pl-fees |
| An assumed fee: the held series to confirm, in series order; what the owner is asked; confirming keeps the fee as the owner's, overriding takes any PLN fee of zero or more | `TestFeesToConfirm`, `TestAssumedFeeDetail`, `TestConfirmFee`, `TestOverrideFee` | REQ-pl-assumed-fee-confirmed-by-owner, SCEN-pl-assumed-fee-confirmed-by-owner, TEST-pl-fees |
| Coupon dates per type, none for the last period, capitalized types or OTS; one bond's coupon at the period rate, half up; a missing reading | `TestCouponDates`, `TestCoupon`, `TestCouponWithoutItsReading` in [coupon_test.go](../../internal/jurisdiction/pl/coupon_test.go) | REQ-pl-coupon-payments, SCEN-pl-coupon-payments, TEST-pl-coupons |
| Matches the issuer's worked early-redemption examples | `TestValueLotMatchesWorkedExamples` | REQ-decision-d37-1-follow-issuer-tables, REQ-decision-d37-3-belka-half-up, TEST-pl-official |
| Belka tax 19%, half up, none in IKE, IKZE or OKI; the wrappers' keys | `TestBelkaTax`, `TestBelkaRate`, `TestTaxWrapperNames` in [tax_test.go](../../internal/jurisdiction/pl/tax_test.go) | REQ-pl-values-per-wrapper, REQ-decision-d37-3-belka-half-up, REQ-pl-tax-wrappers, TEST-pl-tax |
| Tax takes the rate from before the event | `TestTaxRateCutoff`; `TestTaxRateUsesTheTableBeforeTheEvent` in valuation | REQ-pl-tax-fx-rate-date, SCEN-pl-tax-fx-rate-date, TEST-pl-tax |

TEST-pl-value and TEST-pl-official also validate the firm requirement REQ-AUTO-30FD669113CEFE3B (bond lots are valued, from D-9). Most cases are synthetic lots worked out by hand in each case's comment; a taxable case's tax and net columns are its liquidation value, through the pack. `official_test.go` checks against published sources instead: the issuer's daily interest tables (EDO, TOS, COI and ROR series, held in IKE, where no fee is charged) and the worked examples on the offer pages (EDO, TOS, ROS, DOR, ROR and OTS). Three of the table cases (two EDO1133 days and one TOS0128 day) are days where rounding the base after each year, as the TOS letter words it, would be one grosz off. No test compares with the open-source reference valuers listed in R-5. ROD is covered only by parsing and structure tests.

Run them with `task test`, or just this package with `go test ./internal/jurisdiction/pl/...`.

## Not built yet

- **D-9**: an import of the bond service's export, if one exists (OQ-22).
- **D-97**: the fee table's rows for series sold after November 2026 wait for a release that reviews their issue letters; until then those series carry the latest reviewed fee as assumed, for the owner to confirm.
- **D-145**: OKI's rate for 2028 on and its exempt amounts for 2030 on come from the finance minister's announcements, added with each release; none is announced yet, so those years' taxes wait for the release that adds them.

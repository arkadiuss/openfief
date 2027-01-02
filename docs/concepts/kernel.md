---
title: Kernel
description: The shared value types for exact decimals, currencies, money, quantities and calendar dates, and the shape of a record's ID, that every bounded context uses.
covers:
  - internal/kernel/**
---

The kernel, `internal/kernel`, holds the few value types that every bounded context needs: exact decimal numbers, currencies, money, quantities and calendar dates, and the rule of what a record's ID looks like (`IsRecordID`), which nothing that starts as one of OpenFief's secrets meets. It also holds what the owner reads of an error. It exists so that no code anywhere does money arithmetic in `float64`, every amount carries its currency, and a date never drifts with a time zone. It is pure: no I/O, no clock, no logging.

## Concepts

**Shared kernel.** In domain-driven design (Eric Evans, 2003), a shared kernel is a small model that several bounded contexts agree to use together, so they don't each invent their own money type. OpenFief's [code organization](../dev/code-organization.md) names `internal/kernel` as that shared kernel. Today the [ledger](ledger.md), [valuation](valuation.md), [ingest](ingest.md) and `jurisdiction/pl` contexts use it.

**Exact decimals.** Binary floating point can't represent most decimal fractions: in `float64`, 0.1 + 0.2 is 0.30000000000000004. That is fine for physics and wrong for money. `Decimal` wraps [shopspring/decimal](https://github.com/shopspring/decimal), an arbitrary-precision base-10 number, so adding, subtracting and multiplying never lose a digit. Only two operations drop digits, rounding and division, and both make the caller say how.

**Bounded parsing (D-184).** Arbitrary precision has a price: `1E+2000000000` is thirteen bytes of text but a two-billion-digit number, which `String`, `Round` and every sum after them would have to write out. `ParseDecimal`, which every number from outside goes through (statements, NBP, EODHD and GUS answers, what the owner types), refuses text longer than `MaxDecimalBytes` (256) and an exponent beyond ±`MaxDecimalExponent` (100), so a spreadsheet's `1.5E-7` still parses. Its errors never quote the text, which can be an amount (GR-12).

**Rounding modes.** A rounding mode says what happens to the digits that are dropped. The kernel has three:

- *Half-even* rounds to the nearest value and sends a tie to the even digit: 2.345 becomes 2.34, 2.355 becomes 2.36. Also called banker's rounding, and the default of IEEE 754 floating point, it avoids drifting upward over many roundings. The ledger uses it to split a [lot](../glossary.md)'s cost (D-34).
- *Half-up* rounds to the nearest value and sends a tie away from zero: 2.345 becomes 2.35 and -2.345 becomes -2.35. The Polish [jurisdiction pack](../glossary.md) uses it for Belka tax (D-37).
- *Down* drops the digits, toward zero: 2.349 and -2.349 become 2.34 and -2.34.

The kernel never picks a mode or a number of places on its own. Tax rules, NBP tables and broker statements each round their own way, so that choice belongs to the caller.

**Divide last, round once.** A quotient is rarely exact (1 / 3), so `Quo` always takes a number of places and a rounding mode. Callers keep the numerator exact and divide last, so a result is rounded exactly once. For example, a bond's accrued interest of 100 × 5.35% × 100 days / 365 is computed as 535 / 365 and rounded half-up to 1.47.

**[Currency](../glossary.md).** An ISO 4217 alphabetic code such as PLN or USD. The kernel checks the format (three upper-case ASCII letters), not membership in the current ISO list, so a new or historic code in a broker statement doesn't stop an import. `Currency.Places` says how many decimal places its smallest unit has: two, none for a currency such as JPY, or three for one such as KWD.

**[Money](../glossary.md).** An exact amount in one currency. Money keeps its original currency (D-20): nothing in the kernel converts. Adding, subtracting or comparing amounts in two currencies is an error, not a silently wrong number. Converting is an explicit FX step in [valuation](valuation.md), with a rate and a date.

**[Quantity](../glossary.md).** An exact number of units of an instrument: shares, fund units or bonds. It may be fractional, and the type allows negative values, which the ledger uses for units leaving a holding.

**[Date](../glossary.md).** A calendar date with no time of day and no time zone, written YYYY-MM-DD. Prices are end of day (D-21), and broker rows carry a trade date, not an instant. Using Go's `time.Time` for these invites off-by-one-day bugs when a time zone or a daylight-saving change slips in.

## How it works

Each type is a small struct with unexported fields, so its contents can only be set through its constructors, and every operation returns a new value.

| File | What it holds |
|---|---|
| [decimal.go](../../internal/kernel/decimal.go) | `Decimal`, `ParseDecimal`, `NewDecimal`, `RoundingMode` and `Round` |
| [quotient.go](../../internal/kernel/quotient.go) | `Decimal.Quo`, division rounded once |
| [currency.go](../../internal/kernel/currency.go) | `Currency`, `ParseCurrency`, `Currency.Places` |
| [money.go](../../internal/kernel/money.go) | `Money`, `NewMoney`, `ParseMoney`, `CurrencyMismatchError` |
| [quantity.go](../../internal/kernel/quantity.go) | `Quantity`, `NewQuantity`, `ParseQuantity` |
| [date.go](../../internal/kernel/date.go) | `Date`, `NewDate`, `ParseDate` |
| [refusal.go](../../internal/kernel/refusal.go) | `PublicText`, `RefusalError`, `Refuse`, `PublicTextOf`, `PublicTextOr` |

```mermaid
classDiagram
  direction LR
  class Decimal {
    -v shopspring decimal
    +Add(e) Decimal
    +Sub(e) Decimal
    +Neg() Decimal
    +Mul(e) Decimal
    +Round(places, mode)
    +Quo(e, places, mode)
    +Cmp(e) int
    +Equal(e) bool
  }
  class RoundingMode {
    <<enumeration>>
    RoundHalfEven
    RoundHalfUp
    RoundDown
  }
  class Currency {
    -code string
    +Equal(o) bool
    +IsZero() bool
    +Places() int32
  }
  class Money {
    -amount Decimal
    -currency Currency
    +Add(o)
    +Sub(o)
    +Cmp(o)
    +Neg() Money
    +Mul(factor) Money
    +Round(places, mode)
  }
  class Quantity {
    -d Decimal
    +Add(o) Quantity
    +Sub(o) Quantity
    +Decimal() Decimal
  }
  class Date {
    -year int
    -month Month
    -day int
    +AddDays(n) Date
    +DaysUntil(e) int
    +Compare(e) int
  }
  class CurrencyMismatchError {
    +Left Currency
    +Right Currency
  }
  Money *-- Decimal : amount
  Money *-- Currency : currency
  Quantity *-- Decimal
  Decimal ..> RoundingMode : Round and Quo take one
  Money ..> CurrencyMismatchError : Add, Sub and Cmp return
```

**Decimal.** `Add`, `Sub`, `Neg` and `Mul` are exact and can't fail. `Round(places, mode)` returns an error only for a mode outside the three constants (`ErrUnknownRoundingMode`). `Equal` and `Cmp` compare numerically, so 1.50 equals 1.5, and `String` drops trailing zeros. `ParseDecimal` accepts a plain decimal such as `-12.345` and rejects a comma separator (`ErrInvalidDecimal`).

**Quo.** `Quo` rounds the exact quotient itself, in one step, with the same tie rules as `Round`. It takes the quotient truncated toward zero at the requested places (`QuoRem`), then compares twice the remainder with the divisor times one unit at that place, which tells whether the dropped part is below, at or above half a unit:

```mermaid
flowchart TD
  A["d.Quo(e, places, mode)"] --> B{"e is zero?"}
  B -- yes --> Z["ErrDivisionByZero"]
  B -- no --> C["QuoRem: q truncated toward zero, remainder r"]
  C --> D["half: compare 2 times abs(r) with abs(e) times one unit"]
  D --> E{"mode"}
  E -- RoundDown --> F["q"]
  E -- RoundHalfUp --> G["at or above half: q plus one unit away from zero"]
  E -- RoundHalfEven --> H["above half, or a tie with an odd last digit: q plus one unit away from zero"]
  E -- "any other" --> Y["ErrUnknownRoundingMode"]
```

**Currency and money.** `ParseCurrency` is the only way to make a `Currency`; the zero value means no currency. `Money.Add`, `Sub` and `Cmp` return a `*CurrencyMismatchError` naming both currencies when they differ, including when one side has no currency. `Money.Equal` returns false across currencies instead of failing. `Money.Mul` multiplies by a unitless `Decimal`, typically `Quantity.Decimal()` for a price times a quantity, and keeps the currency; round the product with `Money.Round` when a rule says to.

**Zero values.** A zero `Decimal` or `Quantity` is 0. A zero `Currency` or `Date` means "none" and reports `IsZero`. A zero `Money` is 0 with no currency; the ledger's transaction constructors read any zero amount as "no fee" or "no withholding tax".

**Date.** `NewDate` rejects a date that doesn't exist, such as 2026-02-30, instead of rolling it into March as Go's `time.Date` would. `ParseDate` accepts only `YYYY-MM-DD`: no time, no day-first form. Arithmetic (`AddDays`, `DaysUntil`, `Compare`) runs on midnight UTC, so a daylight-saving change in Europe never shifts a day. Dates compare with `==`.

**Errors.** Parse failures wrap sentinel errors (`ErrInvalidDecimal`, `ErrInvalidCurrency`, `ErrInvalidDate`), so callers test them with `errors.Is`. Division by zero is `ErrDivisionByZero`. Nothing in the kernel panics.

### What the owner reads of an error

An error's own text is for the log and the code: each layer wraps the one below, so it grows into a chain such as "in one transaction with its audit entry: deleting it: ...". The owner reads a **public text** instead, a `PublicText` ([refusal.go](../../internal/kernel/refusal.go)): one or two plain sentences that say what wasn't done, why, and what to do next. "This account still has 3 transactions, so it can't be deleted. If they are bond lots entered by mistake, delete the lots first."

- A sentinel error is a `RefusalError` with both texts, `Text` and `Public`. Both are constants and name no value.
- `Refuse(ErrInvalidBondLot, public)` gives one case a text that knows more than its sentinel, such as which field is wrong. `errors.Is` and `errors.As` still find everything the error wraps.
- An error type whose text holds a value, such as `ledger.AccountInUseError` with its count, has a `PublicText` method.

`PublicTextOf(err)`, or `PublicTextOr(err, general)` with a general text of the caller's own, reads the text back: the outermost one that `Refuse` or a type gave, else that of the last sentinel in the chain, because an error names its category before its reason (`"%w: %w"`). An error nobody wrote a text for gives `TextFailed`, which says that something went wrong and that the log names it, never the error's own words.

```mermaid
flowchart LR
  err["an error, wrapped by each layer"] --> code{"a refusal the service knows?"}
  code -- yes --> pub["its Connect code and PublicTextOf(err)"]
  code -- no --> failed["INTERNAL and TextFailed"]
  err --> log["the log: LogSafe(err)"]
```

Every Connect service of the core for the owner answers that way, and the [read API](read-api.md#errors-logs-and-headers) with fixed texts of its own, and an [architecture test](../dev/code-organization.md#architecture-tests) lets it make a Connect error of nothing else. A public text names no broker account number, and not whether something exists to someone who may not see it: they get the answer for something that doesn't exist.

### Unavailable, not refused

`ErrAuthzUnavailable` and `ErrAuditUnavailable` ([unavailable.go](../../internal/kernel/unavailable.go)) say that the authorization model or the audit log could not answer now, so a change was refused for want of an answer and not on its merits (D-164, D-211). A Connect adapter answers either as "unavailable, try again", and `kernel.Unavailable` returns the one an error wraps, so the adapters share one rule. An audit log is unavailable when its entry can't be enqueued in the outbox, in the transaction of the change ([Identity](identity.md#the-outbox)): the change is not made. Because the change's stores share that one transaction and connection, a statement of any of them that fails and is not handled inside a savepoint rolls the whole change back.

### The database's session timeouts

A change holds its transaction, and its locks, for as long as it runs, so the core bounds what a connection may hold up (D-211). `newPool` ([tracing.go](../../cmd/core/tracing.go), [dbtimeouts.go](../../cmd/core/dbtimeouts.go)) starts every connection of the core's pool with two session timeouts, as runtime parameters of the connection, so they hold for everything the core runs on its pool and for any database it runs on, the bundled one, the demo's and the owner's own, with no setting on the server or the role:

| Timeout | Default | What it bounds | Set with |
|---|---|---|---|
| `statement_timeout` | 2 minutes | any one statement, such as one that waits on a lock for ever | `OPENFIEF_DB_STATEMENT_TIMEOUT` |
| `idle_in_transaction_session_timeout` | 2 minutes | a transaction left idle between two statements, which the database ends and rolls back, so a change whose process hangs holds no lock beyond it | `OPENFIEF_DB_IDLE_IN_TRANSACTION_TIMEOUT` |

Each is a Go duration such as `90s`, and `0` turns it off. A parameter the connection string itself names (`OPENFIEF_DSN` with `?statement_timeout=5000`, in milliseconds) wins over the environment and the default. The statement timeout also bounds the advisory lock a replica waits on while another applies a migration. A connector's delivery is bigger than any other statement of the core, so its transaction sets its own, each statement 5 minutes by default (`--sync-delivery-timeout`, `SET LOCAL`, which ends with the transaction), and a delivery that runs past it fails whole ([Identity](identity.md#syncs-and-the-command-line)). The use cases of fiefs set a shorter limit on what they wait for a lock, and a kill has two connections of its own ([Fiefs](fiefs.md)). The demo's loader, `cmd/demo-seed`, which connects with its own connection string, sets neither: it is a one-off job that loads in long transactions.

## Decisions

- **GR-12**: `LogSafe(err, known...)` describes an error for a log line by the known errors in its chain, which the caller vouches name a rule and never a value, or else only by the Go type of each innermost error, every branch of joined errors included. Either way it gives a database error's SQLSTATE (D-309). The core's own last log line, when a command fails, is written this way too. Every context's log sinks use it with their own known errors; the kernel trusts none by itself, but names a `RefusalError` that wraps nothing, whose text is a constant.
- **D-20**: amounts keep their original currency; money never converts.
- **D-21**: end-of-day data, so dates carry no time of day.
- **D-34**: the half-even mode the ledger's lot-cost split uses.
- **D-37**: the half-up mode the Polish pack's Belka tax uses.
- **D-62**: no code assumes PLN; the kernel has no default currency.

The kernel follows all of these. It provides the rounding modes; the rules that pick one live with their callers. [code-organization.md](../dev/code-organization.md) lists money, currency, quantity and date as the kernel's contents; the kernel also holds `Decimal`, `RoundingMode` and `Quo`, which those types are built on.

## Verification

The kernel's tests are table tests in package `kernel_test`, so they use only its public API. Each row below names the behavior, the test that proves it, and the kibi requirement it verifies.

| Behavior | Test | kibi |
|---|---|---|
| Add, subtract and multiply are exact; long numbers keep every digit | `TestDecimalArithmeticIsExact`, `TestParseDecimal` in [decimal_test.go](../../internal/kernel/decimal_test.go) | REQ-kernel-decimal-exact, SCEN-kernel-decimal-exact, TEST-kernel-decimal |
| Each rounding mode handles ties and negatives as described above; an unknown mode fails | `TestDecimalRound` in [decimal_test.go](../../internal/kernel/decimal_test.go), `TestMoneyMulAndRound` in [money_test.go](../../internal/kernel/money_test.go) | REQ-kernel-decimal-exact |
| A quotient is rounded once to the caller's places and mode; dividing by zero fails | `TestDecimalQuo` in [quotient_test.go](../../internal/kernel/quotient_test.go) | REQ-kernel-decimal-quotient, SCEN-kernel-decimal-quotient-rounded-once, TEST-kernel-decimal-quo |
| Only three upper-case ASCII letters make a currency | `TestParseCurrency` in [currency_test.go](../../internal/kernel/currency_test.go) | REQ-kernel-currency-code, SCEN-kernel-currency-code, TEST-kernel-currency |
| Money never mixes currencies, and every result keeps its currency | `TestMoneyNeverMixesCurrencies`, `TestMoneyKeepsOriginalCurrency`, `TestMoneyEqualNeedsSameCurrency` in [money_test.go](../../internal/kernel/money_test.go) | REQ-kernel-money-currency-mismatch, SCEN-kernel-money-mixed-currencies, TEST-kernel-money |
| Dates reject impossible days and times, and day arithmetic survives leap days and daylight saving | `TestParseDate`, `TestNewDate`, `TestDateArithmetic`, `TestDateCompare`, `TestDateZeroValue` in [date_test.go](../../internal/kernel/date_test.go) | REQ-kernel-calendar-date, SCEN-kernel-calendar-date, TEST-kernel-date |
| The owner reads the text written for the case, else the sentinel's, else the general one, never the chain; an error keeps its own text and chain; a log line names a sentinel by its fixed text | `TestPublicTextOf`, `TestRefuse`, `TestLogSafeNamesASentinelByItsFixedText` in [refusal_test.go](../../internal/kernel/refusal_test.go) | REQ-kernel-public-text, SCEN-kernel-public-text, TEST-kernel-refusal |
| Every Connect error of the core is made of a public text | `TestRules`, `TestArchitecture` in [tools/archtest](../../tools/archtest/refusals.go) | REQ-tooling-archtest-public-texts, SCEN-tooling-archtest-public-texts |
| Quantities are exact and may be fractional | `TestQuantityArithmetic`, `TestQuantityCompare`, `TestParseQuantity` in [quantity_test.go](../../internal/kernel/quantity_test.go) | TEST-kernel-quantity |

Run them with `task test` (all unit tests), or `go test ./internal/kernel/...` for this package alone. The kernel has no database code, so `task test:pg` doesn't cover it. To trace a requirement, run `node_modules/.bin/kibi search "<question>"` from the repository root.

When reviewing a change here, check three things the tests pin down: no operation rounds unless it takes a `RoundingMode`; no `Money` method returns a result for two currencies; and no `Date` path goes through local time.

## Not built yet

Nothing. Converting between currencies and choosing the reporting currency (D-20, D-62) are decided, but they belong to valuation, not the kernel.

---
title: Ledger
description: How OpenFief records each account's transactions in an append-only, versioned double-entry log and derives holdings, FIFO lots and balance checks from it.
covers:
  - internal/ledger/**
  - proto/openfief/ledger/**
  - sdk/go/gen/openfief/ledger/**
---

The ledger is OpenFief's record of what happened in each account: the core's system of record for transactions and tax lots (D-2). Connectors hand it transactions and the balances the broker reports ([Ingest](ingest.md)). It keeps every version of every transaction for good, and derives holdings, lots and cash from the current versions. It exists because existing trackers can't hold what OpenFief must get exactly right, such as FIFO tax lots ([DESIGN.md](../DESIGN.md) §3.1).

## Concepts

**Accounts.** An [account](../glossary.md) is one account at an institution, such as one IBKR linked account: an ID, the institution that holds it and a name. That is all the ledger keeps of it. Which [sleeve](../glossary.md) it is in is the [portfolio](portfolio.md) context's, and its [payout setting](../glossary.md) the [ingest](ingest.md) context's, each keyed by the account's ID ([code-organization.md](../dev/code-organization.md)); the ledger knows nothing of either and imports neither context.

**Double-entry bookkeeping.** Documented by Luca Pacioli in 1494, double-entry records every event as [postings](../glossary.md) that sum to zero, so money never appears or vanishes. Here each [transaction](../glossary.md) is booked inside one account, to [ledger accounts](../glossary.md) of six kinds: cash per currency, a holding per instrument, and fee, withholding-tax, FX and equity per currency (D-19, D-33). Equity is the counterpart of what crosses the account's edge: deposits, withdrawals and opening lots. Postings must sum to zero *in every currency separately*. A currency exchange therefore goes through an FX ledger account in each currency, and no exchange rate is stored; the two amounts imply it. A posting's sign is from its ledger account's side: positive means that ledger account received something (cash in, units in, a fee paid, tax withheld).

**[Instruments](../glossary.md).** Something that can be held, identified by an ISIN (ISO 6166) whose check digit is valid plus the symbol it is listed under on its venue (D-35). The check digit is the Luhn mod 10 sum, with letters counted as 10 to 35, so most typos, such as one wrong or two swapped digits, are caught at the boundary. The same ISIN on two venues is two instruments.

**An append-only, versioned log.** Accountants correct a book by recording the correction, never by erasing what was written; event sourcing applies the same idea to software, keeping the history of changes rather than only the latest state. The ledger keys each transaction by its source plus the institution's own ID for it (D-18). A key's first import is version 1. Re-importing the same content changes nothing, so imports are idempotent. Changed content, such as a broker's corrected amount, becomes the next version, which supersedes the current one; the old one is kept. Only current versions count toward anything. A [deletion](../glossary.md) is a version too: it supersedes the current one and records nothing, so the owner can take back a lot entered by mistake while the log keeps it (D-100), together with the coupons booked for it and their cash (D-154, [Ingest](ingest.md#treasury-bond-lots)).

**Holdings and cash.** A [holding](../glossary.md) is the number of units of one instrument in one account at the end of a date. It is never stored: it is the sum of the holding postings of the account's current transactions up to that date. Cash per currency is derived the same way.

**[Lots](../glossary.md) and FIFO.** A lot is a quantity acquired on a date at a cost. A sale consumes lots first in, first out: the oldest first. That is the order Polish capital-gains tax uses (R-9). An *opening lot* is one the broker reported as held at go-live, with its original open date and cost (D-23). Selling part of a lot splits its cost: the sold part's cost is rounded half-even to two decimal places, and the lot keeps the exact rest, so the two always add up to the original (D-34). Three single-unit sales from a lot of 3 units costing 100.00 take 33.33, 33.34 and 33.33. Fees are not lot cost; they go to the fee ledger account. A lot still carries the fees of the buy that opened it, split with its units the same way, because the tax cost of a sale includes them (D-150). Broker rows carry no reliable time of day, so within one date acquisitions apply before disposals (D-35).

**Seeding at go-live.** OpenFief doesn't replay an account's full history. It seeds the account once, at go-live, with its opening lots and its opening cash, both against equity (D-23, D-33), and imports transactions from then on. Opening cash is an ordinary deposit, or a withdrawal for a negative balance, whose ID marks it as opening cash. Seeding an account that is already seeded is refused, unless it is exactly the same seeding again, which changes nothing. A hand-entered treasury bond account is never seeded: each lot is a deposit and a buy on its purchase date, so its history starts at its first purchase (D-98). Such an account seeded with opening lots before that rule keeps them, and may still receive them one at a time on its go-live date, each keyed on its own.

**[Balance assertions](../glossary.md).** A broker-reported balance of cash in one currency, or units of one instrument, at the end of a date. Plain-text accounting tools such as Ledger and Beancount use the same device to catch import mistakes. The ledger checks each one against the balance it derives. A mismatch is a flagged [assertion check](../glossary.md) for the owner to resolve; the import that found it is kept (D-18).

**[Display names](../glossary.md).** The ledger identifies an instrument by ISIN and venue symbol, which say little to a person, so each ISIN can have a display name (D-197). The first name a connector delivers for an ISIN stays its delivered name; the owner can rename it, and the owner's latest name wins (`ledger.CurrentInstrumentNames`, [instrumentname.go](../../internal/ledger/instrumentname.go)). A name is cleaned before it is kept: white space trimmed and collapsed, at most 200 characters, no control characters (`CleanInstrumentName`); a delivered name that isn't valid is left out rather than failing the delivery (`FirstDeliveredNames`).

**[Transfers](../glossary.md) between the owner's accounts.** Money the owner moves from one of their accounts to another arrives as two unrelated rows: a withdrawal in one account and a deposit in the other. Nothing in a broker's export says they are the same money, so the owner says so (D-105). The read API suggests pairs ([Read API](read-api.md#transfers)), and the owner confirms or rejects each one. The ledger keeps each decision as a *transfer link*: the withdrawal's and the deposit's transaction keys with the decision. A pair can be linked only when the current versions of its legs are a withdrawal and a deposit, neither opening cash, in different accounts, of exactly the same amount and currency, dated at most five calendar days apart (`CheckTransfer`, `TransferWindowDays`). A leg belongs to at most one confirmed transfer. Links are versioned and append-only like transactions: changing one's mind appends the pair's next version, which supersedes the earlier ones, and repeating the current decision appends nothing (`DecideTransferLink`). Only confirmed transfers stay out of the time-weighted return's cash flows; that rule is the read API's.

## How it works

Three packages, following the [layout](../dev/code-organization.md):

- `ledger` ([doc.go](../../internal/ledger/doc.go)): the domain, as pure functions over values.
- `ledger/app` ([doc.go](../../internal/ledger/app/doc.go)): the use cases in `app.Ledger`, and the `Store` port they need.
- `ledger/postgres` ([doc.go](../../internal/ledger/postgres/doc.go)): `postgres.Store`, the PostgreSQL adapter, and `Migrate` with the embedded schema.

```mermaid
classDiagram
  direction LR
  class VersionedTransaction {
    Transaction
    Version int
  }
  class Transaction {
    Key TransactionKey
    Account AccountID
    Kind TransactionKind
    Date Date
    LotOpened Date
    Description string
  }
  class TransactionKey {
    Source string
    ExternalID string
  }
  class Posting {
    Book Book
    Amount Money
    Quantity Quantity
  }
  class Book {
    Kind BookKind
    Currency Currency
    Instrument Instrument
  }
  class Instrument {
    ISIN ISIN
    Symbol string
  }
  class BalanceAssertion {
    Account AccountID
    Date Date
    Book Book
    Balance Decimal
    Entered bool
  }
  class Lot {
    Instrument Instrument
    Opened Date
    Quantity Quantity
    Cost Money
    Opening bool
    Origin TransactionKey
  }
  class Account {
    ID AccountID
    Institution string
    Name string
  }
  VersionedTransaction *-- Transaction
  Transaction *-- TransactionKey : Key
  Transaction "1" *-- "2..*" Posting : Postings
  Transaction --> Account : booked in
  Posting --> Book : to
  Book --> Instrument : holding only
  BalanceAssertion --> Book : cash or holding
  Lot ..> Transaction : derived, Origin
```

**Ledger accounts.** `Book` is the Go name for a ledger account, kept comparable so it can be a map key ([account.go](../../internal/ledger/account.go)). A holding has an instrument and no currency; every other kind has a currency and no instrument. Ledger accounts aren't stored rows: a posting names its own. `BookKind.String` gives the stored names: `cash`, `holding`, `fee`, `withholding-tax`, `fx`, `equity`, `income`.

**Booking events.** Connectors build transactions with the constructors in [events.go](../../internal/ledger/events.go), which take a `TransactionHeader` (key, account, date) and return a validated `Transaction`:

| Constructor | Kind | Postings (ledger account: amount) |
|---|---|---|
| `NewBuy` | `buy` | holding: +cost and +units; cash: −cost |
| `NewSell` | `sell` | holding: −proceeds and −units; cash: +proceeds |
| `NewDividend` | `dividend` | holding: −gross, no units; withholding tax: +withheld; cash: +net, left out when zero |
| `NewInterest` | `interest` | the same as a dividend: holding: −gross, no units; withholding tax: +withheld; cash: +net, left out when zero |
| `NewFee` | `fee` | fee: +fee; cash: −fee |
| `NewFXConversion` | `fx-conversion` | cash: −sold; FX of the sold currency: +sold; FX of the bought currency: −bought; cash: +bought |
| `NewDeposit` | `deposit` | cash: +amount; equity: −amount |
| `NewWithdrawal` | `withdrawal` | cash: −amount; equity: +amount |
| `NewOpeningLot` | `opening-lot` | holding: +cost and +units; equity: −cost; `LotOpened` set to the broker's open date |
| `NewDeletion` | `deletion` | none: a version that deletes its key's transaction |
| `NewRedemption` | `redemption` | holding: −value, −units; withholding tax: +tax; cash: +(value − tax) |
| `NewCashIncome` | `cash-income` | income: −amount; withholding tax: +withheld; cash: +net, left out when zero. A negative amount: income: +size; cash: −size, nothing withheld |

A buy, sell or FX conversion with a non-zero fee adds fee: +fee and cash: −fee, in the fee's own currency, which may differ from the cost's. A [redemption](../glossary.md) is a holding its issuer redeems, such as a treasury bond at maturity (D-135): the units leave at their redemption value, the tax withheld at source goes to withholding tax and the rest to cash. Its lots are consumed FIFO like a sale's, but it is no sale, so `Sales` and the capital-gains tax leave it out: the issuer withholds its tax. Interest is income paid on a holding, such as a treasury bond's coupon, which D-101 books as interest rather than as a dividend; the read API, the built-in UI and the Ghostfolio view tell the two apart. [Cash income](../glossary.md) is income that no holding produces, such as XTB's interest on uninvested cash, net of the tax withheld from it, or a closed CFD's result (D-152): its source is the income ledger account of its currency instead of a holding, and a loss is negative cash income, which takes cash out. It is no deposit, so performance counts it as return ([Read API](read-api.md)). Units must be positive, a dividend's or interest's withholding must be in the gross amount's currency and not exceed it, and an FX conversion needs two different currencies. `Transaction.Validate` ([transaction.go](../../internal/ledger/transaction.go)) then checks the header (a key, an account, a known kind and a date; only an opening lot has a `LotOpened`, on or before `Date`), at least two postings (a deletion has none), each posting against its ledger account, and the sums per currency. An unbalanced transaction returns an `*UnbalancedError` with the first currency, in code order, that is off and by how much; anything else malformed wraps `ErrInvalidTransaction`.

**Versions.** `DecideImport` ([version.go](../../internal/ledger/version.go)) takes every stored version of a key and the incoming transaction, and returns an `ImportResult`: `ImportNew` as version 1, `ImportUnchanged` with the current version, or `ImportNewVersion` with the next number and the version it supersedes. Content is compared by `Fingerprint`: a SHA-256 over every field, each prefixed with its length, with postings sorted and numbers in canonical form. Posting order and trailing zeros (1.50 against 1.5) don't change it; the description or account does. Changing a row back to earlier content is one more version. A key's stored versions must be numbered 1..n, or the log is refused with `ErrInvalidLog`. A deletion (`NewDeletion`, D-100) of a key that has no version fails with `ErrNothingToDelete`; of a key that has one, it is the next version; deleting again is unchanged, and importing the transaction again is one more version, which brings it back. `CurrentTransactions` keeps the highest version of each key, in date order, then by key, and leaves out a key whose highest version is a deletion, so every derivation below ignores it.

**Importing.** `Ledger.Import` ([import.go](../../internal/ledger/app/import.go)) runs in one database transaction through `Store.InTx`, so it commits whole or not at all:

```mermaid
sequenceDiagram
  autonumber
  participant C as Caller
  participant L as app.Ledger
  participant S as postgres.Store
  participant D as ledger domain
  C->>L: Import or Seed(txs, assertions)
  L->>S: InTx: BEGIN
  L->>D: Validate every transaction and assertion
  L->>S: Account(id) for each account they name
  opt Seed only, each account of txs in ID order
    L->>S: LockAccount(id), then Log(id)
    L->>D: DecideSeed(log, id, txs)
    Note over L,D: seeded and changed: AlreadySeededError, roll back
  end
  loop each transaction, sorted by key
    L->>S: Versions(key)
    L->>D: DecideImport(versions, tx)
    alt new key or changed content
      L->>S: Append(next version) in a savepoint
      Note over L,S: on ErrVersionConflict reload and decide again, at most 3 attempts
    else unchanged
      Note over L: nothing written
    end
  end
  loop each account the transactions and assertions name
    L->>S: Log(account) and AssertionChecks(account)
    L->>D: CheckBalanceAssertion for stored and incoming assertions
    L->>S: SaveAssertionCheck(matched or flagged)
  end
  L->>L: run import hooks, such as valuation's ImportHook
  L->>S: COMMIT, or ROLLBACK on any error
  L-->>C: ImportSummary
```

Transactions are appended in key order so two concurrent imports never wait on each other's keys in a cycle. If another import appended the same version first, the store returns `ErrVersionConflict` and `Import` reloads; after `MaxAppendAttempts` (3) it fails with a `*VersionConflictError`, and nothing is kept. Incoming assertions replace stored ones with the same date and ledger account. Each result is stored as an `AssertionCheck` with status `AssertionMatched` or `AssertionFlagged` and the derived balance ([check.go](../../internal/ledger/app/check.go)). The `ImportSummary` counts `Unchanged`, `New` and `NewVersions`, in total and per account (`Accounts`; `PerAccount()` adds each account's flagged checks, for a batch's counts per account, D-199), lists the `Checks` (`Flagged()` filters them), and gives `EarliestAffected`: per account, the earliest date whose current transactions changed, including the date and account of a superseded version. An `ImportHook` runs last, inside the transaction; its error rolls the import back. The valuation context's hook, `Store.ImportHook` in [queue.go](../../internal/valuation/postgres/queue.go), turns `EarliestAffected` into River revaluation jobs on the import's own transaction, which it reaches through the ledger store's `WithTx` (D-36; see [Valuation](valuation.md)).

**Seeding.** `Ledger.Seed` ([seed.go](../../internal/ledger/app/seed.go)) is `Import` with a guard in front, for an ingest opening batch. Inside the transaction it takes each account of the incoming transactions in ID order, locks it with `Store.LockAccount`, loads its log, and asks `ledger.DecideSeed` ([seed.go](../../internal/ledger/seed.go)). An account is seeded when its current transactions include a seeding one (`IsSeeded`): an opening lot, or opening cash, meaning a deposit or withdrawal whose external ID starts with `OpeningCashPrefix` (`opening-cash:`). Connectors build opening cash with `NewOpeningCash` and key it with `OpeningCashID`, `opening-cash:<currency>:<date>`. An account not yet seeded is `SeedFirst`, even if it already has ordinary transactions. For a seeded account, any incoming transaction of it that isn't unchanged, seeding or not, refuses the whole call with an `*AlreadySeededError` (wrapping `ErrAlreadySeeded`), and nothing is written for any account. If all of them are unchanged, the decision is `SeedUnchanged` and `ImportSummary.AlreadySeeded` lists the account. An account's go-live date is the date of its latest current seeding transaction (`ledger.GoLive`; `Ledger.GoLive` reads it from the store), which ingest asks to pick each sync's mode and to leave out what a seeding already holds (D-95, [Ingest](ingest.md#scheduling-syncs)). `Ledger.AddOpeningLots` is the guard for a manually entered account that receives its opening lots one at a time (D-98): it locks each account the same way and asks `ledger.CheckOpeningLots`, which allows only opening lots among the seeding transactions (`ErrNotOpeningLot`), all on one date, and that date must be the account's go-live date when it is seeded, so go-live never moves (`ErrGoLiveMismatch`). An account not yet seeded takes the date as its go-live, unless it already has a current transaction on or before it, which an opening lot would count twice (`ErrBookedBeforeGoLive`). The lots are then imported as `Import` does, so each is new, unchanged or a new version per key. In PostgreSQL the lock is `SELECT ... FOR NO KEY UPDATE` on the account's row, so two seedings of one account wait for each other while imports that only reference it don't; outside `InTx` it fails with `ErrNoTx`.

**Deriving holdings, lots and cash.** Every derivation in [holding.go](../../internal/ledger/holding.go), [assertion.go](../../internal/ledger/assertion.go) and [lot.go](../../internal/ledger/lot.go) starts from the current versions in one account, dated on or before the day asked about. `HoldingOn`, `HoldingsOn` (non-zero only) and `CashOn` sum units or amounts. `EndedHoldingsOn` lists the instruments an account held and holds none of now, each with the last day it was held, the day of the sale for one bought and sold on the same day; [Ingest](ingest.md#what-market-data-connectors-price) prices them until their last close is final. `CheckBalanceAssertion` compares that sum with the reported balance and returns an `*AssertionMismatchError` carrying both. `Sales` ([sale.go](../../internal/ledger/sale.go)) walks one account's current transactions the same way and returns each sell with its proceeds, its fees and the lots it consumed, which a realized gain for tax is counted from (D-128). `LotsOn` builds lots:

```mermaid
flowchart TD
  A["Log: every version of every key"] --> B["CurrentTransactions: highest version of each key"]
  B --> C["This account, dated on or before the day"]
  C --> D{"Next date?"}
  D -- yes --> E["acquisitions: each holding posting with units above 0 opens a Lot at its amount; an opening lot takes LotOpened"]
  E --> F["applyDisposals: each holding posting with units below 0 calls ConsumeFIFO"]
  F --> G{"More units than the lots hold?"}
  G -- yes --> H["OversellError: account, date, transaction, requested and available"]
  G -- no --> D
  D -- no --> I["sortedLots: oldest Opened first, then origin key"]
```

`ConsumeFIFO` takes units oldest first, by open date and then by the acquiring transaction's key. A lot taken in part gives up cost × units taken ÷ units held, rounded half-even to `LotCostPlaces` (2), and keeps the exact rest; a lot taken whole gives up all its remaining cost. An oversell consumes nothing. A lot's cost is the amount on the acquiring holding posting, so fees never enter it. A buy's fees go to the lot it opens as `Lot.Fees`, one per currency, when it acquires one holding (none when it acquires several, since nothing says how to split them), and a lot taken in part splits each fee as it splits its cost; valuation adds them to the lot's cost for tax (D-150). A dividend's holding posting carries no units, so it never touches lots.

**Cash checkpoints.** The owner enters the cash an institution shows for an account on a date ([cash checkpoint](../glossary.md), D-158) through the ledger's `CashCheckpointService`, an owner-only service on the plugin port ([cash_checkpoints.proto](../../proto/openfief/ledger/v1/cash_checkpoints.proto), D-79). `Ledger.RecordCashCheckpoint` ([cashcheckpoints.go](../../internal/ledger/app/cashcheckpoints.go)) stores it through `Import` as a cash balance assertion marked `Entered` (`ledger.CashCheckpoint`, [cashcheckpoint.go](../../internal/ledger/cashcheckpoint.go)), so it is checked like any other and a later checkpoint for the same date and currency replaces it. It changes no transaction, so the derived cash stays what the log says. A mismatch raises an attention item of kind `cash-checkpoint-mismatch` at once through the ledger's `AttentionRaiser` port, which `cmd/core` adapts to the attention items ([cashcheckpoints.go](../../cmd/core/cashcheckpoints.go)); its subject is the account, date and currency and its detail the cash shown, the cash derived and the difference (`ledger.CheckpointSubject`, `ledger.CheckpointDetail`). The attention context's own check of the same kind keeps the item in step when a later import changes the derived cash ([Attention](attention.md)). `Ledger.BookCashDifference` derives the cash on the checkpoint's date again and books the difference with `ledger.CashDifference` as an ordinary manual transaction through `Import`: a deposit when the institution shows more, a withdrawal when it shows less, against equity, so the difference is money in or out and never return. It is dated on the checkpoint, keyed `owner:cash-checkpoint` with the date, currency and both balances, so a second click books nothing new, and it clears the item. A checkpoint the owner never entered fails with `ErrUnknownCheckpoint`, one that matches with `ledger.ErrNoCashDifference`. The source prefix `owner:` keeps these keys apart from every connector's `plugin:` keys. `CashCheckpoints.Record` and `CashCheckpoints.BookDifference` check the owner's session, then ask the authorizer whether the owner may change the account (D-163), as the transfer decisions do; a refusal stores and books nothing. The checkpoints are read through the read API's balance assertions, marked `entered`, which the views serve only for an account the caller may view.

**Queries.** `app.Ledger` ([query.go](../../internal/ledger/app/query.go)) answers `CurrentTransactions`, `HoldingsOn`, `EndedHoldingsOn`, `LotsOn`, `CashOn` and `AssertionChecks` per account, and `Accounts` and `Account`. Each per-account query refuses an account that isn't stored with `ErrUnknownAccount`. `Store.Log` returns every version of every key that has *any* version in the account, so a correction that moves a transaction to another account still supersedes it there. `SaveAccount` stores a valid account ([ledger.go](../../internal/ledger/app/ledger.go)); the sleeve it goes in is the portfolio context's `Registry.PlaceAccount` ([Portfolio](portfolio.md)), which reads the account from the ledger through `Account`.

**The whole-log check.** D-200's second criterion asks that every transaction's postings sum to zero per currency and that a check over the whole log passes. `ledger.CheckLog` ([logcheck.go](../../internal/ledger/logcheck.go)) takes every stored version of every transaction, current or superseded, in any order, and returns a `LogCheck`: the transactions by key, the versions and the superseded ones, per account and in all, every version whose postings don't sum to zero in a currency (`UnbalancedVersion`, one per currency), the postings of the whole log added up per currency (`Sums`), and every version listed with its key, kind and whether a later one superseded it (`Logged`). A version listed twice, as two accounts' logs list a transaction a correction moved between them, counts once; `Balanced` holds when no version is unbalanced, and then every sum is zero. `Ledger.CheckLog` ([checklog.go](../../internal/ledger/app/checklog.go)) reads every stored account's log, and those of the removed ones, and checks them together; it counts the removed accounts' part apart (`LogCheck.Removed`, `removed` in the report) and lists none of them. The owner runs it as `core check ledger [--account ID]` in the core's pod through Kubernetes exec, as `core check balances` runs ([Read API](read-api.md#the-owners-balance-check)); [checkledger.go](../../cmd/core/checkledger.go) writes the report as JSON to the terminal, with the stored versions of the account `--account` names, and logs only that it ran, with its counts (GR-12). The end-to-end data path runs it after its imports ([pipeline.md](../dev/pipeline.md#not-built-yet)).

**PostgreSQL.** `Migrate` applies the SQL files embedded from `migrations/` ([0001_ledger.sql](../../internal/ledger/postgres/migrations/0001_ledger.sql) to [0009_recorded_changes.sql](../../internal/ledger/postgres/migrations/0009_recorded_changes.sql)) in one transaction, under an advisory lock, and records them in `ledger.schema_migrations`. Migrations 0002 and 0003 once kept sleeves and sleeve kinds here, and 0006 and 0007 the payout setting; 0008 drops them all, with nothing copied, since nothing stored before the first release is migrated (D-161): the portfolio and ingest schemas keep them now. The schema it leaves:

```mermaid
erDiagram
  account_records ||--o{ transaction_versions : "account_id"
  transaction_versions ||--|{ postings : "version_id"
  account_records ||--o{ assertion_checks : "account_id"
  account_records {
    text id PK
    text institution
    text name
    boolean opened_on_seeding_day
    timestamptz removed_at "a deleted account with history"
  }
  transaction_versions {
    bigint id PK
    text source "UNIQUE with external_id, version"
    text external_id
    integer version "1..n per key"
    text kind
    date date
    date lot_opened "opening lots only"
    char fingerprint "checked on load"
  }
  postings {
    bigint version_id PK
    integer position PK "order given"
    text book_kind
    char isin "holdings only"
    text symbol "holdings only"
    numeric amount
    char currency
    numeric quantity "0 unless holding"
  }
  assertion_checks {
    text account_id PK
    date date PK
    text book PK
    numeric balance
    text status "matched or flagged"
    numeric derived
    boolean entered "a cash checkpoint the owner entered"
  }
```

The database enforces the log's rules for every role, with triggers rather than `REVOKE`, because in M0 the core connects as the schema's owner ([0001_ledger.sql](../../internal/ledger/postgres/migrations/0001_ledger.sql)). An `UPDATE`, `DELETE` or `TRUNCATE` of versions or postings fails with SQLSTATE `OFA01`. A version whose predecessor is missing fails with `OFA02`. Postings can be added only to the version the same transaction just inserted. The triggers guard against the core's own bugs, not against a role that may switch them off: the table's owner, which is the role the core connects as, can (`ALTER TABLE ... DISABLE TRIGGER`), as can a superuser. If a trigger is switched off and a row changed anyway, the stored fingerprint no longer matches and loading fails with `ErrCorruptLog`. `Store.Append` ([log.go](../../internal/ledger/postgres/log.go)) writes a version and its postings in a savepoint, so a refused append leaves the import's transaction usable, and maps the unique `(source, external_id, version)` violation to `app.ErrVersionConflict`. Amounts and quantities are `numeric`, read back as text into `kernel.Decimal`. `Store.WithTx` hands the open `pgx.Tx` to work that must commit with the import; valuation's hook inserts its River jobs through it (D-36). Sleeves and sleeve kinds are stored in this schema too. Migration 0002 adds `ledger.sleeve_kinds` with the six built-in kinds, gives every sleeve a `kind` and an `offensive_override`, and backfills sleeves stored before kinds: defensive to core, offensive to satellite. A trigger refuses changing a kind's key or default role. Migration 0003 renames the override to `role_override` (D-71), sets it on stored sleeves whose role differs from their kind's, and adds a trigger that refuses a sleeve whose override isn't set exactly then. Migration 0004 adds the kinds `interest` (D-101) and `deletion` (D-100) to the kinds a version may have. Migration 0009 adds an index for the read API's recent activity (D-193): `Store.RecordedChanges` ([recorded.go](../../internal/ledger/postgres/recorded.go)) lists the coupons booked, an interest transaction's versions, and the corrections, every version after a transaction's first, deletions included, newest first by `recorded_at` and then row ID, a page at a time after a given version's time and ID. Each comes as an `app.RecordedVersion` with its postings, checked against its fingerprint like the rest of the log. Migration 0011 adds `entered` to `ledger.assertion_checks`, true only for a cash checkpoint, which must be cash (D-158).

#### Deleting an account

The owner deletes an account that has no current transactions (D-120), such as one that only ever held a mistyped bond lot. The log still names it, and its foreign keys need its row, so `ledger.DecideRemoval` ([inuse.go](../../internal/ledger/inuse.go)) has three outcomes:

| The account | What happens |
|---|---|
| has a current transaction, one whose latest version is no deletion | refused with `*AccountInUseError`, which says how many it has |
| has history only: superseded versions, deletions or balance assertion checks | its row stays, with `removed_at` set |
| was never named by the log | its row is erased |

A removed account is out of every answer because of where the filter is, not because each reader remembers it. The rows are in `ledger.account_records`, and `ledger.accounts` is a view of those not removed ([0014_removed_accounts.sql](../../internal/ledger/postgres/migrations/0014_removed_accounts.sql)). `Store.Account` and `Store.Accounts` read the view, every reader of the ledger starts from one of them, and so do the other contexts, which keep only the account's ID. `RecordedChanges`, which reads the log across accounts, joins the view as well. Three things read removed accounts on purpose: `RemovedAccounts` lists their IDs; the whole-log check goes through their history too and counts it apart (`LogCheck.Removed`); and `NewAccountID` gives an account created again under the same name an ID no removed account had, `bonds_2` after `bonds`. A name never makes an ID with `_`, so the two can't meet, and since connectors scope keys to the account's ID, neither can their transactions.

Balance assertion checks don't keep an account. They compare the balance an institution showed with the one the transactions derive, and with no transaction left they check nothing. They stay stored as history, and no query reaches them, because they are read per listed account.

A deletion can't lose or hide a transaction booked at the same moment. It locks the account's row `FOR UPDATE` first and counts the transactions in the next statement, and each insert of a version or a check takes a key-share lock on the same row in a trigger. So a deletion waits for the bookings under way and then counts them, and a booking that comes second is refused with SQLSTATE `OFA03`, which `Append` returns as `ErrUnknownAccount`: the whole import rolls back, and its connector's next sync no longer asks for the account.

```mermaid
sequenceDiagram
  participant O as Owner's deletion
  participant R as account_records row
  participant I as An import
  O->>R: SELECT … FOR UPDATE
  I->>R: INSERT a version: the trigger asks FOR KEY SHARE
  Note over I,R: waits
  O->>O: count current transactions: none
  O->>R: set removed_at, COMMIT
  R-->>I: the row is removed
  I-->>I: OFA03: roll back, ErrUnknownAccount
```

Display names live in `ledger.instrument_names` ([0010_instrument_names.sql](../../internal/ledger/postgres/migrations/0010_instrument_names.sql)), one row per name, append-only with the same triggers as the log; a partial unique index keeps one delivered name per ISIN, so a later delivery's `INSERT ... ON CONFLICT DO NOTHING` changes nothing, while each of the owner's renames is a row of its own (`Store.AppendInstrumentNames`, `InstrumentNames`, [names.go](../../internal/ledger/postgres/names.go)). `app.Names` ([names.go](../../internal/ledger/app/names.go)) is the use case: `Deliver` keeps a connector's first names, `Current` gives each ISIN's name, and `Rename` is the owner's, through `InstrumentService.RenameInstrument` ([instruments.proto](../../proto/openfief/ledger/v1/instruments.proto), [connectapi/instruments.go](../../internal/ledger/connectapi/instruments.go)), one owner-only service on the core's plugin port like the `TransferService` (D-79): it asks the authorizer that the owner may change every account whose transactions post to the instrument (D-163), and refuses a malformed ISIN or an invalid name with `INVALID_ARGUMENT`.

Transfer links live in `ledger.transfer_links` ([0005_transfer_links.sql](../../internal/ledger/postgres/migrations/0005_transfer_links.sql)), one row per version of a pair, with the same triggers as the log: `UPDATE`, `DELETE` and `TRUNCATE` fail with `OFA01`, a version without its predecessor with `OFA02`. `Ledger.DecideTransfer` ([transfers.go](../../internal/ledger/app/transfers.go)) runs in one database transaction: it locks the table against other decisions (`LockTransferLinks`, `LOCK TABLE ... IN EXCLUSIVE MODE`, which lets reads through), loads the current versions of both legs by key, checks them, decides and appends. Two confirmations racing for one deposit therefore can't both pass the check. `app.Transfers` puts the owner check (D-79) in front of it, with its own `Owners` port and `ErrNoSession` and `ErrNotOwner`, then asks the core's [authorizer](../glossary.md) through the port's `Changeable` whether the owner may change the accounts of both stored legs (D-163, `Ledger.TransferAccounts`); a leg in an account it may not change refuses the decision with `ErrNotOwner`.

**Re-keying an instrument** (D-214). When a treasury bond series held under its [provisional ISIN](../glossary.md) gets its [registry ISIN](../glossary.md), `Ledger.RekeyInstrument` ([rekey.go](../../internal/ledger/app/rekey.go)) moves every account's holding of it: each current transaction that posts to it gets a new version under the same key, worded and dated as it is, whose postings name the registry's instrument instead (`ledger.Rekeyed`, [rekey.go](../../internal/ledger/rekey.go)), so it supersedes the old one and keeps it (D-18). It is one database transaction: each account is locked in ID order, each new version is decided against its key's current version as it is appended, so an import landing meanwhile is re-keyed rather than overwritten, the touched accounts' balance assertions are checked, and the import hooks enqueue the revaluation from the first day re-keyed (D-36). With nothing posting to the provisional instrument it changes nothing, so it can run again. `Names.RekeyInstrument` gives the registry's ISIN the display names the provisional one showed, the first one delivered and the owner's latest rename, each only while it has none of that kind (`ledger.RekeyedNames`); names stay with their ISIN, append-only.

### Tracing

With tracing on ([Send traces to a collector](../guides/tracing.md)), each import, seed and addition of opening lots runs in a span `ledger.import` that names which of the three it is, never the transactions, and each query in it is a child span named by its SQL operation alone. The revaluations it queues carry the trace in their job's metadata.

### The owner's changes are audited

The ledger store runs its statements on a `DB` (`postgres.DB`, a pool or anything that answers as one), which the core makes join the transaction of an audited change, so the change's writes in the ledger and its audit entry commit together ([Identity](identity.md#the-outbox)). The owner's decisions on a suggested transfer (`transfer_confirmed`, `transfer_rejected`, naming the accounts of the stored legs), the cash checkpoints entered and their differences booked (`cash_checkpoint_recorded`, `cash_difference_booked`, naming the account, never the amount) and an instrument's display name (`instrument_renamed`, naming the instrument by ISIN, never the name) each write an entry of the audit log, once, through the `ChangeAuditor` port of [audit.go](../../internal/ledger/app/audit.go), which `cmd/core` fills with the owner's sessions: the entry is kept only if the change succeeds, and a change the log can't record is not made ([Identity](identity.md#the-audit-log), D-211). A ledger with no auditor, as the tools that build it without a core have, enters nothing.

## Decisions

- **GR-12**: its Connect services answer a failure with its [public text](kernel.md#what-the-owner-reads-of-an-error), never its own, and log it only through `kernel.LogSafe`: by the known errors in its chain, or else its innermost error's type, never its text, which may carry an amount, an ISIN or an account number; `TestFailuresLogNoValues` drives every sink with such failures against a deny-list.
- **D-2**: the core is the system of record for transactions and lots.
- **D-14, D-55**: the ledger lives in PostgreSQL, in its own schema.
- **D-18**: append-only versioned log, idempotent re-imports, flagged balance assertions.
- **D-120**: `Ledger.DeleteAccount` ([deletions.go](../../internal/ledger/app/deletions.go)) deletes an account with no current transaction, and the log keeps its history (D-18): [Deleting an account](#deleting-an-account). Sleeves and kinds are deleted in the portfolio context ([Portfolio](portfolio.md)). `HasTransactionsFrom` tells whether an account holds a transaction from a key source prefix, which a broker account's remap checks.
- **D-19**: double-entry postings across cash, holding, fee, withholding-tax and FX.
- **D-20**: amounts keep their original currency; conversion is in [valuation](valuation.md).
- **D-23**: opening lots and cash at go-live; an account is seeded once.
- **D-33**: an equity ledger account per currency as counterpart, opening cash included.
- **D-34**: half-even two-place cost split, exact remainder, fees outside cost.
- **D-35**: ISIN with check digit plus venue symbol; acquisitions first.
- **D-36**: `EarliestAffected`, import hooks and `WithTx` feed valuation's River queue.
- **D-105**: the owner confirms or rejects suggested transfers; each decision is a versioned, append-only transfer link. The rule that a rejection is stored too, so that a rejected pair is not suggested again, and that a leg belongs to at most one confirmed transfer, are this context's reading of D-105.
- **D-197**: an instrument's display name, the first a connector delivers for its ISIN, which the owner can rename. Keeping names per ISIN rather than per listing, keeping every rename, and asking the authorizer for every account that holds the instrument are this context's readings.
- **D-131**: a confirmed link whose legs no longer match after a correction is broken (`BrokenTransferLinks`): its current legs fail `CheckTransfer`, or a leg has no current version. It stops counting, and the [attention items](attention.md) list it until the owner rejects the pair, which `DecideTransfer` allows without checking the legs, or a correction makes them match. Confirming the corrected pair then means confirming it among the suggestions, after rejecting the broken one, since a confirmed link still takes its legs.
- **D-98**: a hand-entered bond lot is a deposit and a buy on its purchase date, booked through `Import`; an account seeded with opening lots before that rule may still receive them one at a time on its go-live date (`AddOpeningLots`, `CheckOpeningLots`).
- **D-135**: a matured bond is a redemption, a transaction kind of its own (`NewRedemption`, migration 0006). The account's payout setting is the ingest context's ([Ingest](ingest.md)).
- **D-168**: the owner can mark an account as opened on its seeding day (`Account.OpenedOnSeedingDay`; migration 0013 added `opened_on_seeding_day` to `ledger.accounts`, today `ledger.account_records`, false for accounts stored before, so their seeding still moves the default start). The ledger only keeps the mark; the read API's charts' start reads it ([Read API](read-api.md#the-performance-series)).
- **D-100**: a deletion is a version with no postings that supersedes the current one; nothing is erased.
- **D-101**: interest is a transaction kind of its own, posted like a dividend.
- **D-153**: when the owner corrects a ticker's ISIN, ingest books its rows anew, as new versions that supersede the old ones, and `Ledger.WithdrawAssertions` ([withdraw.go](../../internal/ledger/app/withdraw.go)) removes the checks of the holding assertions made of the old instrument, which no longer hold. Only holding assertions are withdrawn, never cash, and the log is untouched: the assertion checks were never append-only.
- **D-152**: cash income is a transaction kind of its own, `cash-income`, posted against a ledger account kind of its own, `income`, with any tax withheld (migration 0012). That its counterpart is a new income ledger account rather than equity, which stays the counterpart of what enters or leaves from outside, and that a negative amount is a loss with nothing withheld, are this context's reading of D-152.
- **D-158**: the owner's cash checkpoint is a balance assertion marked entered (migration 0011 adds `entered` to `ledger.assertion_checks`); a mismatch raises an attention item, and the difference is booked as a deposit or withdrawal by default, or as cash income when the owner says it is income or a fee (`DifferenceBooking`), never by overwriting the derived cash. That the item is raised at once through a port and kept in step by the attention context's check, that the key names both balances, and that a broker's assertion for the same date and currency replaces the owner's (and the other way round) are this context's reading of D-158.

Where the code differs from DESIGN.md's wording: D-19 calls the holding ledger account "position"; the code uses `BookHolding`, the glossary's term. The ER diagram in DESIGN.md §3.3 shows holdings and lots as entities; the code stores neither and computes both from the log on every query.
## Verification

| Behavior | Tests | kibi |
|---|---|---|
| A transfer decision needs the change of both legs' accounts; the accounts of a pair's stored legs | `TestTransfersNeedTheChangeOfBothAccounts`, `TestTransferAccounts` ([app/transfers_test.go](../../internal/ledger/app/transfers_test.go)); the denied case of `TestTransferServiceErrors` ([connectapi/transfers_test.go](../../internal/ledger/connectapi/transfers_test.go)) | REQ-identity-authz-one-interface, REQ-core-authz-change-refused, TEST-ledger-app-authz |
| A re-key moves a provisional instrument's holding postings to the registry's instrument, nothing else, so the new version supersedes the old one; every account's transactions posting to it get one new version under the same key in one database transaction, the hooks see the first day re-keyed, and running it again changes nothing; display names carry over once (D-214) | `TestRekeyed`, `TestRekeyedNames` ([rekey_test.go](../../internal/ledger/rekey_test.go)); `TestRekeyInstrument`, `TestNamesRekeyInstrument` ([app/rekey_test.go](../../internal/ledger/app/rekey_test.go)) | REQ-ledger-rekey-new-versions, TEST-ledger-rekey, TEST-ledger-app-rekey |
| An account with no current transaction is deleted: erased when the log never named it, hidden from every list otherwise, with its versions and checks kept and nothing written into it any more; a booking at the same moment keeps the account or is refused; a new account of its name gets another ID; the whole-log check counts its history apart; a transfer link whose legs were both deleted is not broken | `TestDecideRemoval`, `TestNewAccountID`, `TestLogCheckSetApart` ([removal_test.go](../../internal/ledger/removal_test.go)); `TestDeleteRegistered`, `TestRemovedAccount` ([app/deletions_test.go](../../internal/ledger/app/deletions_test.go)); `TestDeleteRegistered`, `TestRemovedAccountKeepsTheLog`, `TestDeleteAccountWithChecksOnly`, `TestDeleteAccountRaces` ([postgres/deletions_test.go](../../internal/ledger/postgres/deletions_test.go), `task test:pg`); `TestBrokenTransferLinks` | REQ-ledger-removed-account-keeps-log, REQ-ledger-account-removal-race |
| The coupons and corrections, newest first, a page at a time | `TestRecordedChanges`, `TestRecordedChangesPages` ([postgres/recorded_test.go](../../internal/ledger/postgres/recorded_test.go), `task test:pg`) | REQ-ledger-recorded-changes-pages |
| Postings sum to zero per currency; an unbalanced transaction names the currency and amount | `TestTransactionValidate` ([transaction_test.go](../../internal/ledger/transaction_test.go)), `TestPropertyPostingsSumToZeroPerCurrency` ([property_test.go](../../internal/ledger/property_test.go)) | REQ-ledger-postings-zero-sum, REQ-ledger-posting-ledger-account |
| The whole-log check: every version, current or superseded, summed per currency, each unbalanced one named, counts per account, a moved version counted once; `core check ledger` writes it as JSON and logs only counts | `TestCheckLog` ([logcheck_test.go](../../internal/ledger/logcheck_test.go), [app/checklog_test.go](../../internal/ledger/app/checklog_test.go)), `TestParseCheckLedger`, `TestCheckLedger` ([checkledger_test.go](../../cmd/core/checkledger_test.go), `task test:pg`) | REQ-ledger-whole-log-check |
| Each event books the postings in the table above, fees to the fee ledger account; interest and cash income are kinds of their own, cash income with its tax withheld and of either sign; cash income is stored and read back over PostgreSQL | `TestTransactionConstructors`, `TestKindNames` ([events_test.go](../../internal/ledger/events_test.go)), `TestBookValidate` ([account_test.go](../../internal/ledger/account_test.go)), `TestCashIncomeRoundTrip` ([store_test.go](../../internal/ledger/postgres/store_test.go)) | REQ-ledger-cash-income-kind, REQ-ledger-cash-income-tax-withheld, REQ-ledger-event-postings, REQ-ledger-interest-kind, REQ-ledger-opening-lot-entry, REQ-decision-d33-2-equity-counterpart, REQ-decision-d34-3-fees-not-in-lot-cost |
| A deletion supersedes its key's transaction, which drops out of the current versions and stays in the log | `TestDecideImport`, `TestCurrentTransactions` ([version_test.go](../../internal/ledger/version_test.go)), `TestAddOpeningLots` ([app/seed_test.go](../../internal/ledger/app/seed_test.go)), `TestBondLotsOverPostgres` ([seed_test.go](../../internal/ledger/postgres/seed_test.go)) | REQ-ledger-deletion-supersedes, REQ-ingest-bond-lot-delete-supersedes |
| Opening lots one at a time: on the go-live date, idempotent per key, never moving go-live | `TestCheckOpeningLots` ([seed_test.go](../../internal/ledger/seed_test.go)), `TestAddOpeningLots`, `TestBondLotsOverPostgres` | REQ-ledger-opening-lots-one-at-a-time, REQ-ledger-manual-opening-lots-one-at-a-time |
| Accounts, ledger accounts and instruments validate; ISIN check digits | `TestAccountValidate`, `TestBookValidate` ([account_test.go](../../internal/ledger/account_test.go)), `TestParseISIN`, `TestInstrumentValidate` ([instrument_test.go](../../internal/ledger/instrument_test.go)) | REQ-ledger-account-fields, REQ-ledger-isin, REQ-decision-d35-1-instrument-isin-symbol |
| Re-imports are idempotent; changed content supersedes; every field counts | `TestDecideImport`, `TestFingerprintCoversEveryField`, `TestCurrentTransactions` ([version_test.go](../../internal/ledger/version_test.go)), `TestImportAppendsVersions` ([import_test.go](../../internal/ledger/app/import_test.go)) | REQ-ledger-import-idempotent, REQ-ledger-import-supersede, REQ-ledger-current-versions, REQ-ledger-app-import-append |
| Holdings and cash come from current versions only | `TestHoldingOn`, `TestHoldingsOn`, `TestHoldingsOnInvalidLog` ([holding_test.go](../../internal/ledger/holding_test.go)), `TestCashOn` ([assertion_test.go](../../internal/ledger/assertion_test.go)) | REQ-ledger-holding-derivation |
| FIFO order, same-day acquisitions first, cost split, buy fees carried and split with the units (D-150), oversell | `TestConsumeFIFO`, `TestConsumeFIFOCostSplitAddsUp`, `TestConsumeFIFOFeeSplitAddsUp`, `TestLotsOn`, `TestLotsOnOversell` ([lot_test.go](../../internal/ledger/lot_test.go)), `TestPropertyFIFOConsumesOldestFirstAndConservesCost`, `TestPropertyOversellConsumesNothing`, `TestPropertyLotsMatchHolding` ([property_test.go](../../internal/ledger/property_test.go)) | REQ-ledger-fifo, REQ-ledger-lot-cost-split, REQ-ledger-oversell, REQ-decision-d35-2-acquisitions-before-disposals |
| Opening cash is keyed and booked against equity; seeding is decided per account; an account's go-live is its latest seeding transaction's date | `TestOpeningCashID`, `TestNewOpeningCash`, `TestIsSeeding`, `TestIsSeeded`, `TestGoLive`, `TestDecideSeed` ([seed_test.go](../../internal/ledger/seed_test.go)); `TestGoLive` in [app/seed_test.go](../../internal/ledger/app/seed_test.go) | REQ-ledger-seed-opening-cash, REQ-ledger-seed-refuse-reseed, REQ-ledger-go-live |
| Re-seeding is refused and writes nothing; concurrent seedings seed once | `TestSeed`, `TestSeedOfAnUnknownAccount`, `TestConcurrentSeedsSeedOnce` ([seed_test.go](../../internal/ledger/app/seed_test.go)), `TestConcurrentSeedsOverPostgres`, `TestLockAccount` ([seed_test.go](../../internal/ledger/postgres/seed_test.go)) | REQ-ledger-seed-refuse-reseed, REQ-ledger-seed-atomic |
| Assertions are checked, flagged and re-checked after a correction | `TestCheckBalanceAssertion` ([assertion_test.go](../../internal/ledger/assertion_test.go)), `TestImportFlagsAssertionMismatches` ([check_test.go](../../internal/ledger/app/check_test.go)) | REQ-ledger-assertion-mismatch, REQ-ledger-app-assertion-flag |
| An import is atomic, hooks included; racing imports append one version | `TestImportHooksRunInTheImportTransaction` ([hook_test.go](../../internal/ledger/app/hook_test.go)), `TestImportRetriesVersionConflicts`, `TestConcurrentImportsAppendOneVersion` ([import_test.go](../../internal/ledger/app/import_test.go)) | REQ-ledger-app-import-atomic, REQ-ledger-app-version-conflict |
| Accounts and queries; unknown accounts are refused | `TestSaveAccount` ([ledger_test.go](../../internal/ledger/app/ledger_test.go)), `TestPositionsOnADate`, `TestQueriesOfAnUnknownAccount` ([query_test.go](../../internal/ledger/app/query_test.go)) | REQ-ledger-app-accounts, REQ-ledger-app-queries |
| The database refuses changes; fingerprints catch tampering | `TestAppendRefusesAStoredVersion`, `TestLogIsAppendOnlyInTheDatabase`, `TestLoadDetectsAChangedVersion`, `TestImportOverPostgres` ([appendonly_test.go](../../internal/ledger/postgres/appendonly_test.go)) | REQ-ledger-pg-append-only |
| Migrations, round trips, hooks on a real transaction; the schema holds no sleeve and no payout setting | `TestMigrateIsIdempotentAndOwnsTheLedgerSchema`, `TestRegistryRoundTrip`, `TestLogRoundTrip`, `TestAssertionChecksRoundTrip` ([store_test.go](../../internal/ledger/postgres/store_test.go)), `TestImportHookEnqueuesInTheSameTransaction` ([hook_test.go](../../internal/ledger/postgres/hook_test.go)) | REQ-ledger-pg-store-accounts, REQ-ledger-app-import-atomic |
| Transfer links: which pairs can be linked, current versions, corrections, a leg in one confirmed transfer, racing confirmations, append-only storage | `TestTransferAmount`, `TestCheckTransfer`, `TestCurrentTransferLinks`, `TestDecideTransferLink` ([transfer_test.go](../../internal/ledger/transfer_test.go)), `TestDecideTransfer`, `TestTransfersNeedTheOwner`, `TestConcurrentConfirmationsTakeALegOnce` ([app/transfers_test.go](../../internal/ledger/app/transfers_test.go)), `TestTransferLinksRoundTrip`, `TestTransferLinksAreAppendOnly`, `TestDecideTransferOverPostgres` ([postgres/transfers_test.go](../../internal/ledger/postgres/transfers_test.go)) | REQ-ledger-transfer-link-append-only, REQ-ledger-transfer-legs, REQ-ledger-transfer-leg-once, REQ-ledger-transfer-correction |
| A confirmed link a correction broke: found, and rejected without checking its legs | `TestBrokenTransferLinks` ([transferbroken_test.go](../../internal/ledger/transferbroken_test.go)), `TestRejectingABrokenTransfer` ([app/transferbroken_test.go](../../internal/ledger/app/transferbroken_test.go)) | REQ-ledger-transfer-broken-stops-counting, REQ-ledger-transfer-broken-reject |
| Cash checkpoints: stored as an entered assertion that changes no cash; the difference booked as a deposit or withdrawal on its date by default, or as cash income, after which it matches; nothing to book when it matches; the item raised, then cleared; the owner only, and only on an account the authorizer lets the owner change; stored over PostgreSQL | `TestCashDifference`, `TestCheckpointItem`, `TestCashCheckpointIsEnteredCash` ([cashcheckpoint_test.go](../../internal/ledger/cashcheckpoint_test.go)), `TestCashCheckpoints`, `TestCashDifferenceAsCashIncome`, `TestCashCheckpointRefusals`, `TestCashCheckpointsNeedTheOwner` ([app/cashcheckpoints_test.go](../../internal/ledger/app/cashcheckpoints_test.go)), `TestCashCheckpointService`, `TestCashCheckpointServiceRefusals` ([connectapi/cashcheckpoints_test.go](../../internal/ledger/connectapi/cashcheckpoints_test.go)), `TestCashCheckpointRoundTrip` ([postgres/store_test.go](../../internal/ledger/postgres/store_test.go)), `TestCashCheckpointService`, `TestLedgerAttention` ([cmd/core](../../cmd/core/cashcheckpoints_test.go)) | REQ-ledger-owner-enters-institution-cash, REQ-ledger-owner-cash-stored-as-assertion, REQ-ledger-owner-cash-mismatch-attention-item, REQ-ledger-owner-cash-difference-booked, REQ-ledger-owner-cash-difference-default-deposit, REQ-ledger-derived-cash-never-overwritten |
| Valuation's hook enqueues revaluations on the import's transaction | `TestImportHookEnqueuesInTheImportsTransaction`, `TestImportHookNeedsTheLedgersTransaction` ([queue_test.go](../../internal/valuation/postgres/queue_test.go)) | REQ-valuation-enqueue-same-transaction |
| Display names: cleaned, the first delivered kept, the owner's latest winning; the owner's rename refused for a read session, another caller, a malformed ISIN, an empty name or an account the owner may not change; append-only storage | `TestCleanInstrumentName`, `TestCurrentInstrumentNames`, `TestFirstDeliveredNames` ([instrumentname_test.go](../../internal/ledger/instrumentname_test.go)); `TestNamesDeliverAndRename`, `TestNamesRenameRefusals` ([app/names_test.go](../../internal/ledger/app/names_test.go)); `TestInstrumentService` ([connectapi/instruments_test.go](../../internal/ledger/connectapi/instruments_test.go)); `TestInstrumentNames` ([postgres/names_test.go](../../internal/ledger/postgres/names_test.go), `task test:pg`) | REQ-decision-d197-1-instrument-display-name, REQ-ledger-instrument-names |

`task test` runs the domain and `app` tests; the `app` tests use an in-memory store with the same rules ([memstore_test.go](../../internal/ledger/app/memstore_test.go)). The PostgreSQL tests skip unless `OPENFIEF_PG_DSN` is set, so run `task test:pg`: it starts a throwaway PostgreSQL from local binaries (or uses that DSN) and gives each test a fresh, migrated database. One test: `task test:pg -- -run TestLogIsAppendOnlyInTheDatabase -v`. kibi registers each test file as a TEST entry named after it (TEST-ledger-lot, TEST-ledger-app-import and so on), except that [appendonly_test.go](../../internal/ledger/postgres/appendonly_test.go) is TEST-ledger-pg-log and [property_test.go](../../internal/ledger/property_test.go) is TEST-ledger-properties. To find what governs a behavior, run `node_modules/.bin/kibi search "<question>"` from the repository root.

The two halves of D-36 are unit-tested apart: the ledger's hook tests use a stand-in jobs table, and valuation's hook tests use a stand-in ledger transaction (`ledgerTx`). `TestLoadEndToEnd` ([load_test.go](../../cmd/demo-seed/load_test.go)) runs them together: it seeds and imports the demo dataset through `app.Ledger` with valuation's `ImportHook` on PostgreSQL, then checks that every account is valued and no balance assertion is flagged. `task test:pg` runs it too.

Behaviors the tests don't pin down, worth knowing when reviewing:

- `Import` doesn't derive lots, so a sale of more units than held is stored. The `*OversellError` appears when lots are derived (`LotsOn`), while `HoldingsOn` reports a negative holding.
- Assertion checks rerun only for accounts that the incoming transactions and assertions name. When a correction moves a transaction out of an account, that account is in `EarliestAffected`, but its stored checks aren't rerun.
- `Import` has no seed guard: an opening lot or opening cash given to it is appended even into a seeded account. Ingest refuses seeding transactions outside an opening batch (`ErrSeedingOutsideOpening`), except for bond lots, which go through `AddOpeningLots`, so the guard holds on those paths only.
- A deletion carries no account check of its own: it supersedes the key's current version wherever that version is, as any new version does.
- A buy, sell or opening lot with zero cost or proceeds passes the constructors' sign checks, but its cash or equity posting is then empty, so `Validate` rejects the transaction with `ErrInvalidTransaction`.

## Not built yet

- A correction of a booked cash checkpoint difference (D-158): it is an ordinary transaction with no correction of its own; a later checkpoint books a further difference.
- The adapter from `app.ImportSummary` to `ingest.ImportSummary` exists twice, as `cmd/core`'s `ledgerImporter` and `cmd/demo-seed`'s `importer` ([load.go](../../cmd/demo-seed/load.go)), not in a shared package.

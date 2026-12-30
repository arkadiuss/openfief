---
title: Ghostfolio view
description: How the Ghostfolio view keeps the Ghostfolio accounts it owns equal to the record with a reconcile loop, what it projects each transaction and the cash into, and which Ghostfolio versions it supports.
covers:
  - internal/views/ghostfolio/**
  - plugins/ghostfolio/**
---

[Ghostfolio](https://github.com/ghostfolio/ghostfolio) is an open-source portfolio tracker. The Ghostfolio view is the second [view](../glossary.md) M0 ships (D-3): it shows the record in the owner's own Ghostfolio. OpenFief stays the system of record (D-2), so the view only pushes, and whatever the owner changes inside the accounts it owns is changed back on the next sync (D-4). This page explains the reconcile loop, how a transaction becomes Ghostfolio activities and the cash a balance, how the view talks to Ghostfolio, and what is still missing.

## Concepts

**Reconcile loop.** Kubernetes controllers popularized the pattern: instead of sending changes, compare the state you want with the state there is, and change only the difference, again and again. A failed pass leaves nothing half-done that the next pass can't finish, as long as every step is safe to repeat. The view's desired state is the record's projection; the actual state is what its Ghostfolio accounts hold (D-4).

**Activities and owned accounts.** Ghostfolio records an [account](../glossary.md)'s history as *activities* (buy, sell, dividend, fee and a few more), each with a free-text comment. Activity is Ghostfolio's word and appears only inside this adapter; the record's word is [transaction](../glossary.md). The view writes only into its [owned accounts](../glossary.md): the Ghostfolio accounts it created, one per account of the record. Each is created with a UUID the view derives from its instance's name and the account's ID, so every sync finds the same accounts without storing anything, and an account the owner made is never touched (D-64). Each activity's comment is `openfief:` and the transaction's key, which is OpenFief's transaction ID (D-4).

**Ghostfolio's API.** Ghostfolio's documented public API covers only authentication, health, import, export and public pages; accounts, account balances, activities and market data are its web app's internal endpoints, renamed within `/v1` without notice (R-15). An import is not atomic, silently skips an activity it takes for a duplicate (same comment, currency, data source, date, fee, quantity, symbol, type and unit price, in any account), and deleting an asset's last activity deletes the asset and its price history (R-15). Read from Ghostfolio 3.93.0's source: a `MANUAL` asset's symbol is unique across all of Ghostfolio's users, and an import of a `MANUAL` asset the user doesn't have yet reuses the user's `MANUAL` asset of the same name instead. An account's cash is a history of balances, one per date, and the latest one not in the future is its balance. D-64 and D-108 shape the loop around these facts.

## How it works

The package is [internal/views/ghostfolio](../../internal/views/ghostfolio/):

| File | Contents |
|---|---|
| [model.go](../../internal/views/ghostfolio/model.go) | `Activity`, `Account`, `AssetProfile`, `Price`, `Balance`; the derived UUIDs `AccountUUID`, `BondSymbol` and `FeeSymbol`; the rounding to what a double holds |
| [project.go](../../internal/views/ghostfolio/project.go) | `Project`: from `Source` (the record plus the owner's `Listing`s) to `Desired`, and the `Problem`s it leaves out. Pure |
| [plan.go](../../internal/views/ghostfolio/plan.go) | `MakePlan`: from `Desired` and `Actual` to a `Plan`; `CheckPreview`, `Batches`. Pure |
| [record.go](../../internal/views/ghostfolio/record.go) | `ReadRecord`: the read API's accounts, transactions and bond valuations, through the `Record` port |
| [client.go](../../internal/views/ghostfolio/client.go) | `Client`, Ghostfolio's HTTP API, which follows no redirect; `SupportedVersions`, `CheckVersion` |
| [sync.go](../../internal/views/ghostfolio/sync.go) | `Syncer.Sync`, one pass of the loop, through the `Ghostfolio` port |

### One pass

```mermaid
flowchart TD
  start(["Syncer.Sync"]) --> login["Client.Login<br/>security token for a bearer token"]
  login --> version["Client.Version"]
  version -- "outside SupportedVersions" --> unsupported(["ErrUnsupportedVersion: nothing written"])
  version --> user["Client.User"]
  user -- "restricted view on" --> refuse(["ErrRestrictedView: nothing written"])
  user --> read["ReadRecord<br/>read API: accounts, transactions,<br/>bond valuations"]
  read --> project["Project: Desired"]
  project --> actual["Client.Accounts,<br/>Client.Activities and Client.Balances<br/>of the owned accounts"]
  actual --> plan["MakePlan: Plan"]
  plan --> create["create missing owned accounts"]
  create --> pre["delete stale activities an import would<br/>duplicate"]
  pre --> batches["per batch: import dryRun=true,<br/>CheckPreview, import"]
  batches --> del["delete the other stale activities"]
  del --> clear["bulk delete, filtered to each owned account<br/>that should hold nothing"]
  clear --> cash["set the cash balances that differ,<br/>delete those on other dates"]
```

1. **Refuse an unsupported Ghostfolio.** Before reading or changing anything, the sync reads Ghostfolio's version and stops with `ErrUnsupportedVersion` unless `CheckVersion` finds it in `SupportedVersions`, so a Ghostfolio whose internal endpoints may have been renamed is never written to (D-188).
2. **Refuse while the restricted view is on.** Ghostfolio's "restricted view" setting blanks comments, fees and quantities in its responses, so every activity would look stale; the sync stops with `ErrRestrictedView` before reading anything (D-64).
3. **Read and project.** `ReadRecord` reads every account, every page of its current transactions, and, for an account that ever held a treasury bond, its stored valuations from its first bond transaction through its valued-through date, in ranges the read API accepts. `Project` turns them into the desired activities and cash balances.
3. **Plan.** `MakePlan` keeps an activity of an owned account when a desired one agrees with it in every field, comment included. A manually edited activity keeps its comment, so only comparing fields finds the edit (D-64). Every desired activity nothing agrees with is imported; every other activity of an owned account is stale and deleted. So an edit is reverted by importing the right one and deleting the edited one. Cash balances are compared the same way, by account, date and value. An owned account whose account the record no longer has, such as one the owner deleted (D-120), is to hold nothing, so the next steps empty it. The view keeps no list of the accounts it created: `Leftovers` finds one by its ID, which must be the UUID the view derives for an account of its name, so an account of your own never matches.
4. **Import, then delete.** Imports go first, because deleting an asset's last activity would take its price history with it (D-64). The one exception is a stale activity the import would skip as a duplicate, such as one moved to another owned account: Ghostfolio's duplicate check ignores the account, so that one is deleted first, and the import brings back any asset it removed, prices included, since every import carries them. That is the only exception (D-64): an activity on a `MANUAL` asset an earlier version left, such as the bond asset it keyed and named by the series code alone, is deleted after the import like any stale one, and the old asset goes with its last activity. Ghostfolio's import reuses an existing `MANUAL` asset of the same name, so bond assets are named so that no earlier version did (`BondName`), and an import never lands on a leftover. Each batch of at most `BatchSize` (500) activities is sent first with `dryRun=true`, and only when `CheckPreview` finds every activity stored as sent (none a duplicate, each in the same account under the same symbol) is it sent for real. An owned account that should hold nothing but does is emptied with one bulk delete filtered to it; the client refuses a bulk delete with no account filter, which in Ghostfolio deletes every activity the user has (D-64).
5. **Cash.** Each desired balance Ghostfolio lacks, or holds with another value, is set (Ghostfolio keeps one per account and date, so setting replaces), and every balance of an owned account on a date with no desired one is deleted (D-108).

Every step is safe to repeat: accounts are created with the same UUIDs, an activity already imported is kept, a delete of an activity already gone counts as done, and a balance set again is the same balance. A pass that fails halfway is finished by the next one. Run once more, a pass after a complete one changes nothing but the prices it resends.

### From a transaction to activities

| Transaction kind | Activity |
|---|---|
| Buy, opening lot | `BUY` of the holding posting's quantity at its amount divided by the quantity; an opening lot is dated when the lot was first acquired |
| Sell | `SELL` at the proceeds divided by the quantity |
| Redemption, such as a bond at maturity (D-135) | `SELL` at the redemption value divided by the quantity, the tax withheld as its fee |
| Dividend | `DIVIDEND` of quantity 1 at the gross amount, the tax withheld as its fee (D-108) |
| Interest, such as a bond's coupon (D-101) | `INTEREST`, shaped like a `DIVIDEND` |
| Fee | `FEE` against the fee asset of its currency (D-108) |
| FX conversion, deposit, withdrawal | none: they move only cash, which the balance follows |
| Cash income, such as XTB's interest on uninvested cash or a closed CFD's result (D-152) | none: it has no holding to book an activity on, and it moves only cash, which the balance follows |

Fees of a buy or sell in the activity's currency are its fee; a fee or withheld tax in another currency becomes a `FEE` of its own, commented `#fee:` and the currency after the transaction's comment. A treasury bond (an instrument the read API classes as `treasury_bond`) is a `MANUAL` asset: its symbol is `BondSymbol`, a UUID derived from the instance's name, the Ghostfolio user's ID and the series code, and its name `BondName`, the code plus " (OpenFief bond)", which no earlier version used, and every sync sends its whole price history, each stored valuation divided by the quantity held at the end of that day (D-64). A fee asset is a `MANUAL` asset per currency named "OpenFief fees" and the currency, `FeeSymbol` of the instance, the user and the currency (D-108). Symbols are unique across Ghostfolio's users, so keying them by the instance alone would still collide between two installs whose instances share a name (D-134). A listed instrument takes Ghostfolio's data source and symbol, such as `YAHOO` and its ticker, from the owner's listings by ISIN (D-108); an instrument with no listing is left out as a `ProblemUnlisted`, and the rest is still synced.

Interest, such as a bond's coupon (D-101), becomes an `INTEREST` activity, shaped like a `DIVIDEND`: quantity 1 at the gross amount, with the tax withheld as its fee. A [redemption](../glossary.md) (D-135) becomes a `SELL` of its units at the redemption value, with the tax withheld as its fee too; a paid-out coupon's or redemption's withdrawal moves only cash.

### The cash balance

Each owned account is created in the Ghostfolio user's base currency, and its balance history follows the account's cash in that currency (D-108): `Project` sums the account's postings to its cash ledger account in that currency, and gives one balance at the end of each date the sum changes, starting from zero. A transaction left out as a problem still moves the cash. A Ghostfolio account has one balance, in its own currency, so each other currency of the account's cash gets an owned account of its own (D-133): created in that currency with `CashAccountUUID`, a UUID derived from the instance's name, the account's ID and the currency, named by the account's name and the currency's code, such as "Synthetic broker (USD)", and holding only that cash's balance history, computed the same way. It never holds an activity; one there is stale. So Ghostfolio's totals include all of the account's cash. A balance too large for a double leaves out that owned account's balances as a `ProblemTooLarge` naming the account and the currency. Ghostfolio reads the latest balance as the account's cash and carries it forward in its charts.

Ghostfolio stores numbers as IEEE 754 doubles, which print back any decimal of up to 15 significant digits unchanged, so every quantity, price and fee is rounded half to even to 15 significant digits before it is sent. Otherwise a value Ghostfolio can't hold exactly would never compare equal and would be reimported on every sync. Dates go as midnight UTC. A number with more than 15 integer digits, or a key too long for Ghostfolio's 2000-character comment, is left out as a problem; a balance too large leaves out the account's balances.

### The plugin

[plugins/ghostfolio](../../plugins/ghostfolio/) is the [plugin](../glossary.md) image: a thin [main.go](../../plugins/ghostfolio/main.go) and [config.go](../../plugins/ghostfolio/config.go) on the SDK, a [manifest.json](../../plugins/ghostfolio/manifest.json) and a Dockerfile that CI builds and signs like every first-party plugin ([Plugins](plugins.md#first-party-plugins)). It serves nothing: views are clients of the read API (D-49), and the core schedules only connectors, so the plugin runs the loop on its own timer, at start and then every `interval`. A failed pass is logged and tried again sooner, after 5 seconds, doubling up to 5 minutes or the interval, so a pod that starts before its network rules or the core are ready doesn't wait out a whole interval; every step is safe to repeat, and logs carry only counts.

```mermaid
flowchart LR
  subgraph pod["pod plugin-ghostfolio"]
    loop@{ icon: "fief:view", form: "square", label: "loop: Syncer.Sync<br/>every interval", pos: "b", h: 40 }
  end
  core@{ icon: "fief:gate", form: "square", label: "Core<br/>readTokens", pos: "b", h: 40 }
  proxy@{ icon: "fief:egress", form: "square", label: "Egress proxy", pos: "b", h: 40 }
  gf@{ icon: "fief:globe", form: "square", label: "Owner's Ghostfolio", pos: "b", h: 40 }
  secret@{ icon: "fief:secret", form: "square", label: "Secret &lt;instance&gt;--security-token<br/>file security-token", pos: "b", h: 40 }
  loop -- "read API, Bearer:<br/>projected token (openfief-core)" --> core
  loop -- "CONNECT, projected token<br/>(openfief-egress)" --> proxy
  proxy -- "granted host only" --> gf
  secret -.-> loop
```

| Manifest | Value |
|---|---|
| Capabilities | `view` |
| Secrets | role `security-token`, so the instance mounts `<instance>--security-token` (D-89), at `/etc/openfief/ghostfolio`, file `security-token`: the Ghostfolio user's security token, read on every login |
| Egress | no fixed host: `egressFromConfig: ["url"]`, the host of the config's `url`, which the install shows and the grant approves (D-75) |
| In-cluster service | `clusterService` ("a Ghostfolio running in this cluster"): the owner may pick one at install instead of a `url` (D-74) |
| Config | `url`, the owner's Ghostfolio as an https origin such as `https://ghostfolio.example.com`, unless it runs in the cluster; `interval`, a Go duration of at least `5m`, `1h` by default; `listings`, each an `isin` with Ghostfolio's `dataSource` (not `MANUAL`) and `symbol` |

The plugin reads the read API with its own projected ServiceAccount token (audience `openfief-core`, D-27), which the core accepts from view plugins ([Identity](identity.md#in-the-core)). It reaches Ghostfolio one of two ways, and refuses to start with both or neither:

- **An external Ghostfolio**, at the config's `url`: the install shows that host, the grant approves exactly it, and the plugin reaches it through the egress proxy with the SDK's egress client, which refuses plain http (D-32, D-63, D-75).
- **A Ghostfolio in the same cluster**, picked at install as the in-cluster service: the operator passes its ClusterIP and port in `OPENFIEF_CLUSTER_SERVICE_ADDRESS`, and the plugin calls `http://<that address>` directly, without the proxy, so the security token travels unencrypted inside the cluster, as the install warns (D-74).

### The supported versions

`SupportedVersions` is `>=3.93.0 <3.94.0`: the versions the contract test's recordings come from (D-64). The view checks it on every sync, before it changes or deletes anything (D-188). Ghostfolio names its version to a user who isn't an administrator only in the meta of its export, so `Client.Version` reads `GET /api/v1/export` filtered to an activity ID no activity has, which carries none of the owner's activities. A development build's version, `dev`, or anything that isn't `MAJOR.MINOR.PATCH`, is refused too.

The client never follows a redirect (D-188): `NewClient` sends its requests with a copy of the HTTP client it is given whose redirect policy refuses every one with `ErrRedirect`, since a 307 or 308 on the login would send its body, the security token among it, again to wherever the redirect points.

## Decisions

- **D-3, D-4**: the view's reconcile loop over the accounts it created, with the transaction's key in each comment, stale activities deleted and missing ones imported, manual edits reverted.
- **D-64**: UUIDs for owned accounts; import first, bulk deletes always filtered; bonds as `MANUAL` assets with a UUID from the instance and the series code, named so no earlier version did, so leftovers go after the import, and the full price history every sync; edits found by comparing fields; dry runs; refusal under the restricted view; a pinned version range with contract tests.
- **D-214**: a bond's `MANUAL` asset is derived from the instance and its series code and each activity's comment names its transaction's key, neither of which a [re-key](../glossary.md) to the registry's ISIN changes, so the sync after one finds every activity in place: nothing is imported or deleted. The asset profile it sends names the instrument's current ISIN.
- **D-188**: the Ghostfolio's version checked before anything is changed or deleted; no redirect followed.
- **D-108**: dividends of quantity 1 at the gross amount with the tax withheld as the fee; a standalone fee against a `MANUAL` "OpenFief fees" asset per currency; the owned accounts' cash balance following OpenFief's cash; the owner's ISIN listings.
- **D-133**: an owned account per other currency of an account's cash, holding only that balance, with a UUID from the instance, the account and the currency.
- **D-134**: the bond and fee assets' symbols also derive from the Ghostfolio user's ID.
- **D-6, D-27**: the view reads the record only through the read API, with the plugin's projected token.
- **D-74, D-75**: an external Ghostfolio is reached at the host of the config's `url` through the egress proxy; one in the same cluster at the in-cluster service the owner picked, directly. Calling an in-cluster Ghostfolio over plain `http` is this plugin's reading of D-74's "may be plain HTTP"; the manifest has no way to say a service speaks TLS.
- An owned account of a deleted account is emptied, not deleted: the view uses no Ghostfolio call that deletes an account, so you delete the empty one in Ghostfolio. One you renamed, in OpenFief before the view created it or in Ghostfolio after, isn't recognized and keeps its activities. An account the view may no longer read, because you withdrew its grant, is gone from the record as the view sees it, and is emptied too. While the record lists no account at all, nothing is left over (`Leftovers`): that is also what a view installed again sees when its grants ended, and it must not empty everything. So the deletion of your last account isn't cleaned up in Ghostfolio; delete what it left there yourself.
- The owned accounts' UUIDs are derived from the instance's name and the account's ID rather than generated at random and stored: a plugin has a read-only file system and no volume, and a derived UUID makes creating an account safe to repeat. D-64 says the view generates and stores them; this is this package's reading, not the author's.
- Deleting a stale activity before the import it would block is this package's reading of D-64's "import first"; nothing else is deleted before the imports.
- What buys, sells and opening lots become, splitting off fees in another currency and the 15-digit rounding are this package's choices; no decision fixes them.

## Verification

| Behavior | Tests | kibi |
|---|---|---|
| Each kind's activities, fees in another currency, bond prices from valuations, the derived UUIDs, rounding, problems; the cash balances, an owned account per other currency of the cash | `TestDerivedUUIDs`, `TestProject`, `TestProjectAccounts`, `TestProjectBalances`, `TestProjectRejects` in [project_test.go](../../internal/views/ghostfolio/project_test.go) | REQ-views-ghostfolio-projection, REQ-views-ghostfolio-asset-keys, REQ-views-ghostfolio-cash-balances-per-currency, REQ-views-ghostfolio-owned-and-cash-accounts, TEST-views-ghostfolio-project |
| Keep, import, revert, delete, clear, pre-delete of duplicates only, leftover assets deleted after the import; balances set and deleted; dry-run previews; batches | `TestMakePlan`, `TestCheckPreview`, `TestBatches` in [plan_test.go](../../internal/views/ghostfolio/plan_test.go) | REQ-views-ghostfolio-reconcile-cash, REQ-views-ghostfolio-dry-run, REQ-views-ghostfolio-earlier-bond-assets-removed, TEST-views-ghostfolio-plan |
| Over 500 seeded random cases, applying a plan as Ghostfolio does (assets go with their last activity, an import reuses a `MANUAL` asset of the same name) and planning again gives an empty plan; every bond keeps its asset, even from an earlier version's keys; the owner's own activities and balances stay | `TestPlanIsIdempotent` in [plan_property_test.go](../../internal/views/ghostfolio/plan_property_test.go) | REQ-views-ghostfolio-reconcile-cash, TEST-views-ghostfolio-plan-properties |
| A pass's calls in order over a fake Ghostfolio and a paged fake read API; refusals write nothing | `TestSync`, `TestSyncRefuses` in [sync_test.go](../../internal/views/ghostfolio/sync_test.go) | REQ-views-ghostfolio-read-record, REQ-views-ghostfolio-reconcile-cash, TEST-views-ghostfolio-sync |
| A bond re-keyed from its provisional ISIN to the registry's resyncs with nothing imported or deleted (D-214) | `TestSyncAfterRekey` in [sync_test.go](../../internal/views/ghostfolio/sync_test.go) | REQ-views-ghostfolio-rekey-resync, TEST-views-ghostfolio-sync |
| No unfiltered bulk delete or listing; error statuses without bodies | `TestClientNeverDeletesUnfiltered`, `TestClientErrors` in [client_test.go](../../internal/views/ghostfolio/client_test.go) | REQ-views-ghostfolio-client, TEST-views-ghostfolio-client |
| Only 3.93.x is supported; the version read from the export's meta; no redirect followed, the login's 302, 307 and 308 among them, and the caller's client untouched; a sync stops after reading an unsupported version, having written nothing | `TestCheckVersion`, `TestClientVersion`, `TestClientFollowsNoRedirect`, `TestSyncRefusesUnsupportedVersion` in [version_test.go](../../internal/views/ghostfolio/version_test.go) | REQ-views-ghostfolio-checks-version-before-writes, REQ-views-ghostfolio-follows-no-redirect, TEST-views-ghostfolio-version |
| The manifest asks for the view capability, the token Secret, the host of `url` and an in-cluster service; the config is checked; the plugin refuses to start without the core, its instance name, or a Ghostfolio, with both a `url` and an in-cluster service, or with a `url` and no egress proxy; the timer loop | `TestManifest`, `TestConfigParse`, `TestReadSecretFile`, `TestNewSyncer`, `TestNewSyncerWith`, `TestLoop` in [main_test.go](../../plugins/ghostfolio/main_test.go) | REQ-plugins-ghostfolio-plugin, TEST-plugins-ghostfolio-main |
| The loop against a real Ghostfolio 3.93.0: a first sync that moves an earlier version's bond to its new asset and sets the balances, an unchanged second sync, a reverted edit, reverted balances, a deletion with its balance, a cleared account, the restricted view, the owner's own activity and balance untouched | `TestGhostfolioContract` in [contract_test.go](../../internal/views/ghostfolio/contract_test.go) | REQ-views-ghostfolio-version-range, REQ-views-ghostfolio-client, REQ-views-ghostfolio-cash-balances-per-currency, TEST-views-ghostfolio-contract |
| The owned account of an account deleted from the record is emptied; one of the owner's own, or of another view instance, is not; a record without any account empties nothing | `TestSyncEmptiesDeletedAccounts`, `TestSyncKeepsEverythingWithoutAccounts`, `TestLeftovers` in [sync_test.go](../../internal/views/ghostfolio/sync_test.go) | REQ-views-ghostfolio-deleted-account-emptied, REQ-views-ghostfolio-no-accounts-empties-nothing |
| End to end, in its own CI shard on kind and k3d (D-200 criterion 9): the plugin, installed with the CLI over the demo record and a real Ghostfolio 3.93.0 in the cluster as its in-cluster service, makes its owned accounts hold exactly the projection, matching the read API's transactions, bond holdings and cash; a second sync changes nothing; a hand edit is reverted; the owner's own account is untouched | `TestGhostfolio` in [ghostfolio_test.go](../../test/e2e/ghostfolio_test.go), `task e2e:ghostfolio` | REQ-m0-exit-09-ghostfolio, SCEN-e2e-ghostfolio-holds-projection, SCEN-e2e-ghostfolio-second-sync-unchanged, SCEN-e2e-ghostfolio-edit-reverted, TEST-e2e-ghostfolio |

These requirements refine the firm ones imported from D-3, D-4 and D-64. `TestGhostfolioContract` replays hypert recordings made before the version check, so it answers `Version` from the recordings' version without a request; `TestClientVersion` checks that request on an `httptest` server. It replays hypert recordings made against a fresh local `ghostfolio/ghostfolio:3.93.0` with a new anonymous user, its base currency set to PLN, and the synthetic record of [fakes_test.go](../../internal/views/ghostfolio/fakes_test.go); replay checks each request's method, path, query, headers and JSON body. The security and bearer tokens never reach a recording; the test's comment says how to record again. Every other test runs offline over fakes.

## Not built yet

- **Cash in other currencies** than the Ghostfolio user's base currency is left out of the balances (implementation question 11).
- **Cash income as an activity.** Cash income (D-152) moves only the cash balance: Ghostfolio's `INTEREST` needs an asset, and no decision names one for income that no holding produces (implementation question 80).
- **The demo doesn't run the plugin.** The end-to-end suite runs it against a real Ghostfolio in the cluster, in its own shard ([pipeline.md](../dev/pipeline.md#ci-on-pull-requests-and-main)), but with no listings, so listed instruments' activities, which Ghostfolio prices from a data provider outside the cluster, never reach a real Ghostfolio in a test; and no test reaches an external Ghostfolio through the egress proxy.
- **The catalog (D-43).** The plugin is built and signed by CI but not in the catalog.
- **A recorded version check.** The version request follows Ghostfolio 3.93.0's export source, not a recording; the next recording against a real Ghostfolio adds it. The end-to-end shard makes that request of a real Ghostfolio 3.93.0 on every CI run, but its result is no recording.

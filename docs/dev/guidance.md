---
title: Guidance
description: "How every page tells the person what is missing, why and what to do next: the five reasons a place has nothing to show, their look and texts, and how the rule is kept."
---

# Guidance

Anything a person sees or sets up guides them: it says what is missing, why, and what they can do next. The author decided the rule, the pattern and the checks on this page (D-310 to D-317). The texts are the design as drawn. Most of it isn't built yet: [Built-in UI](../concepts/ui.md) describes what is, and the last section here lists what the pages still have to be told.

## The rule in practice

Before a feature that people see is done, walk it twice with nothing set up: once as the owner, once as a viewer.

- Every place that can be empty names one of the five reasons below, and never shows a bare empty table or a figure that says "missing".
- Every reason carries the next step for the person reading: a link or a button for the owner, a sentence for a viewer, who can change nothing.
- A link leads to a place that can do what the link promised. A page that sends someone to install a plugin where plugins can't be installed is a dead end.
- A step that happens outside the UI, such as installing a plugin with the CLI (D-46), is printed as the command to copy.
- The core and the UI name no plugin. What a page says about a connector comes from what the connector declares (D-316).

## The five reasons

| Reason | It means | Pill and mark | Who acts |
|---|---|---|---|
| Loading | Work is under way and ends by itself. | Neutral pill with three dots, *Loading*, and the day the data has reached; `role="status"` | Nobody. The text says so. |
| Off | A switch is off, by choice or by default (D-212). | Neutral pill *Off* | The owner gets a link to the exact setting. A viewer reads that only the owner can change it. |
| Not set up | A step is missing before anything can show. | Warn pill *Not set up* or *No data yet*; Kasztan asleep in a block; one primary button | The owner, with one named next step. |
| Needs you | Something stopped and won't recover by itself. | Danger pill *Stopped*; Kasztan at the drawbridge in a block | The owner. It is also an attention item in the Inbox (D-130). |
| Empty | There is nothing, and that is fine. | No pill; one muted line. Kasztan asleep only for good news, such as *Nothing needs you.* | Nobody. |

Each reason comes in three sizes: a block when a whole card, tab or page has nothing; a line beside other content; a pill in a row or a page head. A block is a title that says what is missing, one or two sentences that say why, and the next step. Status is never color alone: every pill carries its word.

## Words

- The title says what is missing in the person's words: *No statement uploaded yet.*, not *No data*.
- A loading text ends with what to do, which is nothing: *Nothing to do: this clears by itself.*
- A button names what happens next: *Create account and add its lots*, not *Save*.
- Kinds of data get plain names: an index reading is *inflation data*, an FX rate is an *exchange rate*; *prices*, *bond terms* and *statements* keep their names. The glossary's terms stay in tables and on the pages about them.
- Dates are written as the page writes them elsewhere.
- A plugin's own words (D-316) show in a framed box labelled *From the {name} plugin*, as plain text.

## Loading

A connector delivers history from its start to today. The core knows its state and the day delivered through and no total, so the pages show the day reached and no percentage (D-311). Loading becomes *needs you* when the connector's sync keeps failing (D-198) or is an hour overdue.

| Place | Text |
|---|---|
| Overview, status sentence | *One account is still loading its history. Everything else is valued through {day}. Nothing needs you.* |
| Overview, total | Eyebrow *Total on {day} · gross · without one account*. Under the figures, a Loading pill and *Leaves out {account}: its {kind} is still loading, and it is valued through {day} so far. Nothing to do: the total takes it in by itself.* |
| Overview, chart caption | *The line leaves out {account} after {day} while its data loads, and is redrawn by itself.* |
| Overview, *Needs you* | Under the list or the empty state: *In progress: {kind} is still loading. It clears by itself.* |
| Overview, account row | A Loading pill and *through {day}* in place of the value; the sleeve's total reads *still loading*. |
| Account, head | Pill *Loading · valued through {day}* |
| Account, above the figures | *{Kind} is still loading, so this account is valued through {day} for now. Nothing to do: the figures move to today by themselves.* and a link *What is happening* to the Inbox item. |
| Account, figure cards | Under each figure: *on {day}, not today* |
| Inbox, group *In progress* | *Work that is under way and ends by itself. It is not counted beside Inbox, and there is nothing to do.* An item: title *{Kind} is still loading*; *{connector} has delivered {kind} through {day}. Until it reaches today, {account} is valued through that day.*; *Nothing to do: this clears by itself, usually within minutes.*; a disclosure *What is happening: loading since {time}, last delivery {time}*. No acknowledge, no resolve. |
| Inbox, once stopped | Title *{Kind} stopped arriving*, pill *Stopped*; *Three syncs of {connector} failed in a row since {day}: {reason}. Your holdings stay valued through {day}.*; *Retry now*, *Open the plugin*. |

## Plugins page

Each row says what the plugin brings in a sentence, which accounts it feeds, its trust (D-56, D-87), and one status with its next step.

| Status | Text | Next step |
|---|---|---|
| *Loading history* | *{Kind} delivered through {day}. Loading since {time}; it ends by itself.* | none |
| *Up to date*, a connector that syncs | *Synced {time}. Next sync {time}.* | none |
| *Up to date*, files only | *Last statement {day}. It reads files only, so it never syncs by itself.* | none |
| *Not set up* | *No account uses it yet, so it has nothing to fill.* | *Create its account* |
| *Stopped* | *Three syncs failed in a row since {day}: {reason}. Next try {time}.* | *Open it in the Inbox* |
| *Off* | *Agents and models are off, so nothing calls it.* | *Open Settings: Models* |
| *Waits for your approval* | *It runs once what it asks for is approved. See what that is and approve it:* | the command `openfief plugin upgrade {instance} {image}` with the image it already names |
| *Waits for approval*, without a PluginGrant | *Nothing is approved for it, because it has no PluginGrant. Apply one with its name that approves what it asks for. See what that is:* | `kubectl -n openfief describe plugin.openfief.io/{instance}` |
| *Starting* | *It isn't ready yet. This usually ends by itself within a few minutes. If it doesn't, see what keeps it from starting:* | `kubectl -n openfief describe pods -l openfief.io/plugin={instance}`, which names a missing Secret or an image that can't be pulled |

Under the table: *Looking for another institution? The plugin catalog lists the connectors there are, each with its install command.* Wherever a page says a plugin is missing, it prints the install command and links to the catalog.

## The Ask box

Under the field, while no model answers, one muted line: *Answers commands from your own record. AI answers are off.* and, for the owner, *Turn them on in Settings*. A viewer reads *Answers commands from the record shared with you. AI answers are off.*

A free question that no model can take gets a card titled *That question needs an AI model*, the reason, and then *Commands still work:* with commands drawn from the person's own accounts and open items, never fixed examples.

| Reason | The owner reads | Link, on `/settings/models` |
|---|---|---|
| Agents and models are off | *Agents and models are off on this install, which is how every install starts. While they are off, the box answers commands from your own record and sends nothing anywhere.* | *Turn them on in Settings: Models*, the switch |
| The Ask toggle is off | *Models are on, and AI answers in the Ask box are switched off.* | *Switch them on in Settings: Models*, the switch's toggles |
| No model plugin | *Models are on, but no model plugin is installed, so there is no model to ask.* | *See how to install one*, the providers card, which prints the command |
| No model on the route | *Models are on and {plugin} runs, but no model is chosen for the Ask box.* | *Choose one in Settings: Models*, the Ask route |
| Tier not allowed | *The model chosen for the Ask box is in a tier this install doesn't allow.* | *Allow the tier or choose another model*, the tiers card |
| The model failed | Title *The model can't answer right now*. *{model} on {plugin} didn't answer: {reason}.* | *Open the plugin* |
| The budget is used up | Title *The model can't answer right now*. *{model} on {plugin} has used up today's token budget. It answers again from {time}.* | *Change the budget in Settings: Models* |

A viewer reads the same fact without the plugin's or the model's name, and *Only the owner can change this.* in place of the link.

Two commands guide, and both answer from the installation's own state with no model (D-313):

- *What's next?* lists the steps the installation still lacks, the done ones ticked, the next one with its button: sleeves, accounts, then per account its first data, then what is optional.
- *How do I {task}?* gives the steps of one task the same way, and ends with a link to its guide. The tasks are a fixed list, one per journey (below).

## Getting data in

An account gets its data in one of three ways, and the pages on the way say the next step.

- **Add an account** starts with *Where does its data come from?*: one card per installed connector that can feed an account, with the name and the sentence it declares, and *Nothing yet: Create the account now and connect it later. It stays empty until then.* Then name, sleeve and tax wrapper; the rest is folded under *Fees and other details: optional now, changeable later*. The button names the next step: *Create account and add its lots*, *Create account and upload a statement* or *Create account*. A block *Don't see your institution?* explains that a connector plugin brings each institution's data in, prints `openfief plugin install <name> --version <version>` and links to the install guide.
- **The setup wizard's** steps are *Sleeves*, *Accounts*, *First data*. The last one lists each account with its next step, in place of *OpenFief is set up.*
- **An empty account's first tab** shows one block by how its data arrives:

| Its data arrives | Title | Text | Next step |
|---|---|---|---|
| By hand, bond lots | *No bonds entered yet.* | *OpenFief has no connection to the bond registry. Paste the table from the bond service, or enter your lots one by one.* | *Add your bonds* |
| By statement files | *Nothing has been booked yet.* | *This account's data comes from files you export at your broker. The first one seeds the account; later ones add what came after.* | *Upload a statement* |
| By statement files, while its connector takes none | *Nothing has been booked yet.* | as above, and *Its connector takes no file right now: look again in a moment.* | none |
| By lots or files, with more than one connector | *Nothing has been booked yet.*, pill *Not set up* | *This account is connected to more than one connector, so OpenFief can't tell which one takes its files. Delete it on the Accounts page and add it again from one source.* For bonds, *its lots*. | *Go to Accounts* |
| By sync, before the first one | *Nothing has arrived yet.*, pill *Waiting for the first sync* | *{connector} fills this account by itself. Its first sync is due at {time}. Nothing to do, or start it now.* | *Sync now* |
| By sync, its time not known | as above | *{connector} fills this account by itself. Its first sync hasn't run yet. You can start it now.* | *Sync now* |
| By sync, running | *Nothing has arrived yet.*, pill *Syncing* | *{connector} is syncing now. What it brings shows here: look again in a moment.* | none |
| By sync, failing | *Nothing has arrived yet.*, pill *Sync failing* | *{connector} fills this account by itself, but its last sync failed. OpenFief tries again by itself. You can also start it now.* | *Sync now* |
| By sync, which brought nothing here | *Nothing has arrived yet.* | *{connector} fills this account by itself. Its last sync, on {time}, brought nothing for this account. Check on the Accounts page which account at your broker is booked here, or sync again.* | *Sync now* |
| By lots or files, its connector not installed | *Nothing has been booked yet.*, pill *Not set up* | *Its connector {name} isn't installed. Install it again under the same name, or delete the account on the Accounts page and add it again.* | *Go to Accounts* |
| By sync, its connector not installed | as above | *Its connector {name} isn't installed, so nothing arrives.* | *Connect a connector*; *Enter a cash balance instead* |
| Any, its connector waiting for approval | *Nothing has been booked yet.*, pill *Waits for approval* | *Its connector {name} waits for your approval.* | *Go to Plugins* |
| Any, its connector starting | *Nothing has been booked yet.*, pill *Starting* | *Its connector {name} is starting. Look again in a few minutes. If it doesn't start, Plugins shows how to see what keeps it from starting.* The last sentence is left out until OpenFief has checked the plugin, since the page has nothing to show then. | none; *Plugins* links to its row |
| Any, its connector not running for another reason | *Nothing has been booked yet.*, pill *Not running* | *Its connector {name} isn't running.* | *Go to Plugins* |
| No connector | *Nothing brings data into this account.*, pill *Not set up* | *No connector is connected to it, so it stays empty.* | *Connect a connector*; *Enter a cash balance instead* |
| Any, for a viewer | *No data yet.* | *Nothing has been booked in this account. Its holdings and value show here once the owner brings its data in.* | none |

- **The entry action sits in the account's head**, beside *Enter cash balance*: *Add bond lot* or *Upload statement*, whichever the account takes. *Add bond lot* is left out while the core would refuse the lot: without a connector, with more than one, or with one that isn't installed, waits for approval, is starting or doesn't run.
- **Lots in a row.** After a lot is added the form stays open as *Add the next lot* and keeps the purchase date; its buttons are *Add and enter another* and *Add and finish*. The notice reads *Added {series}: {n} bonds bought on {day}. It is being valued now, which usually takes under a minute.* The new row carries a pill *Being valued* and *within a minute* in place of its value. A lot whose value waits for an index reading carries *Waits for a reading* and *after the next sync* instead, and under the table *{series} needs {the inflation reading for {month} or the reference rate for {month}} to be valued. The connector brings it with its next sync, by {time}. Nothing to do.* The time and *Nothing to do.* show only while the next sync is known and the connector isn't failing. When the connector has loaded its history and still lacks the reading, no sync is promised: *OpenFief values it once the reading is in.*
- **Many lots at once** is a box under the form. Above it: *From the bond service: open Moje obligacje, choose Emisja, select the whole table and paste it here. OpenFief works out when you bought the bonds. The tables in Przedterminowy wykup and Lista dyspozycji work too.* and *You see the lots as a table and confirm before anything is booked.* Its help is *Or one lot a line: series, number of bonds, purchase date, such as `EDO0127 100 2017-01-09`. Add `exchange` at the end for bonds you got by exchanging maturing ones.* Spaces, tabs, commas and semicolons separate the fields, and empty lines are skipped. A list takes up to 200 lots, a purchase a month for over sixteen years: *The list has more than 200 lots, so none was added. Enter it in parts.* A line can't carry a series' own terms: such a lot goes through the form. *Check these lots* books nothing. It shows a table of the lines as read (line, series, bonds, bought on, bought for cash or by exchange, cost) with a check on each:

| Check | When | Text |
|---|---|---|
| *Ready* | The lot can be booked as read. | none |
| *Already entered* | The account has this series, date and number of bonds. | *Nothing changes for this lot.* |
| *Changes a lot* | The account has this series and date with another number of bonds, which the new line replaces (D-98). | *You already have this series bought on this day, with {n} bonds. Adding it changes that lot to {m} bonds. Remove the line to keep {n}.* With as many bonds at another cost: *You already have this series bought on this day, with as many bonds at another cost. Adding it changes that lot's cost to this one. Remove the line to keep it.* |
| *Skipped* | The line adds no lot, and nothing is wrong with it. | *Not paid yet, so you don't hold these bonds.*, *No bonds of this series are left: they matured or were redeemed.*, *An order of the kind “{kind}” adds no lot. If you no longer hold the bonds bought in another line, remove that line.* or *Its status is “{status}”. Only orders with the status “Zrealizowana” are added.* |
| *Needs a fix* | The line can't be read with certainty. | What is missing or could be read in two ways, and what to write instead. |
| *Needs a fix* | The line can't be read. | *This line can't be read. Write a series, a number of bonds and a purchase date, such as `EDO0127 100 2017-01-09`.* |
| *Needs a fix* | Two lines name the same series and date. | *Line {k} has the same series and day. Bonds of one series bought on one day are one lot: write their total on one line.* |
| *Needs a fix* | A rule the form checks too is broken. | The form's own sentence for it, without *so the lot wasn't added* or *so nothing was changed*. |

- **What was worked out is said**: under a purchase date *worked out from the maturity date {date}* or *the day of the order*; above the table what the copied table can't tell: *The table you copied doesn't say how the bonds were bought, so each lot is read as bought for cash at 100 PLN a bond. For bonds you got by exchanging maturing ones, write `exchange` at the end of their line.*, *The table may show a series you bought on several days as one row with one date. If so, write one line for each day instead, with the bonds you bought that day.* and *The day an order was placed can differ from the day the bonds were bought, and OpenFief doesn't take off what you redeemed since. Compare both before you add them.* Below the table: *{n} other lines name no bonds and were left out*, which opens them.
- **Terms the owner entered** give way to the published ones, but not silently: *You entered the terms of {series} yourself. Adding a lot of it replaces them with the published ones: the first-year rate {yours} becomes {published}.*, with a tick on the form (*Replace what I entered before*) and *, replace my terms* on the list's button.
- **While a line needs a fix**, the box stays with its lines above the table and nothing is booked: *{a} lines are ready and {b} need a fix. Nothing is booked yet.*, next step *Correct line {k} in the box and check again.*, button *Check again*.
- **Once every line is ready**, the table is the last look: *{a} lots are new and {b} change a lot you have. Nothing is booked yet: compare the table with your purchase history, then add them.* The button counts what it does, *Add {a} lots* or *Add {a} lots and change {b}*, beside a link *Change the lines* that brings the box back. All of them are booked, or none: when booking fails, the table stays and says why. Afterwards the notice reads *Added {a} lots and changed {b}. They are being valued now, which usually takes under a minute.*, without the half that is zero, and each new row is marked as after one lot.
- **The Overview on day one**, with accounts and no data: the status sentence is *Nothing is valued yet: {n} accounts wait for their first data.* and a card *Get your data in* takes the place of the total and the charts: *{m} of {n} accounts have data*, then each account with its next step from the table above, then *The total, the charts and the Inbox fill in as each account gets its data.* *Needs you* reads *Nothing yet. Checks start once an account has data.* A viewer, while none of the accounts they may see has data, reads *No data yet.* in that place, *Nothing has been booked in these accounts. Their holdings and value show here once the owner brings the data in.* and the names of the accounts, without a step.

## Pages that are off

- **Fiefs.** The *Accounts · Fiefs* switch always shows for the owner. With agents off: pill *Off*, *Agents are off.*, *A fief is capital you lease to one AI agent for one thesis, under hard limits you set, and you can revoke it. Every install starts with agents off.*, then one sentence on what this release can do, a button to the agents guide and a link *Open Settings: Models*. With agents on and no fief: *No fiefs yet.* and who proposes one.
- **Model portfolio.** Proposed, not decided (P-122) **(P)**: while it is off, its address says so with pill *Off* and a link to the setting, in place of an error page.
- **Error pages** keep the navigation.

## Keeping the rule

Docs stay current because a page lists the code it covers and a check fails when that code changes without it ([docs.md](docs.md)). Guidance gets the same treatment. The template check comes first, with the shared state block; journeys and their tests follow feature by feature.

- **One journey for each feature people see.** A journey is a kibi scenario ([kibi.md](kibi.md)) named *first use from a fresh install*. It lists every precondition the feature has and, for each one not met, what the page says to the owner and to a viewer. That table is the page's state block, the Ask box's answer to *How do I {task}?*, the script of a browser test, and the outline of the feature's guide page.
- **A template check.** A test over the UI's templates fails on an empty branch that doesn't use the shared state block, the way `design_test.go` fails on a color outside `tokens.css`.
- **A journey test.** A browser test starts from a fresh install and reaches the feature's first result by following only links and buttons the pages offer. It may run a CLI command only when a page printed it.
- **A manifest check.** A connector that feeds accounts must declare its name and its way in (D-316), or the plugin's own tests fail.

## What the pages must be told

A page can only say what it knows. The read API ([Read API](../concepts/read-api.md)) already says why an account's valuations stop where they do: each holding without a value, its first day without one, the reason (a price, an exchange rate or an index reading) and whether the connector it comes from is still loading. An attention item says the same of itself: nothing is wrong yet, and it clears by itself. The rest is still to add:

- For each connector instance: whether it is loading, current or stopped, the day delivered through and since when.
- For a total: the accounts it leaves out, and why.
- For the Ask box: why no model answers, as a fixed value, and when a used-up budget resets.
- For each account: how its data arrives (D-316) and whether anything has arrived.
- For the Fiefs view: whether agents are on.
- For the Inbox: which items are in progress, so they are listed and not counted.
- For many lots at once: a check of a list of lots that books nothing and answers for each lot whether it is ready, already entered, changes a lot, or is refused and why; and a booking of the list that takes all of it or none.


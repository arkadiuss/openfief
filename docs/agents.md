---
title: How agents trade
description: What a fief is and how an AI agent invests inside one. What you sign, the path of one order from the agent to your broker, how much the agent does alone, when it wakes and what it tells you, and how you stop it.
---

OpenFief lets an AI [agent](glossary.md) invest a slice of your money without ever handing it your broker account. The agent gets a [fief](glossary.md): a budget for one investment idea, with limits you sign and can take back. Inside that budget it may propose trades. Everything that makes a trade real is done by OpenFief's own code: checking the limits, asking you, talking to the broker and keeping the books. No prompt can argue with code.

This page follows one fief from the idea to a trade and shows where you stay in control. It describes the decided design, part of which runs, on a demo only; [what runs today](#what-runs-today) is at the end.

## Where a fief sits

Your portfolio is split into [sleeves](glossary.md). A defensive sleeve, such as your bonds or your retirement account, is never available to agents. An offensive sleeve is the part you are willing to put to work, and fiefs are leased from it (D-71).

The money of your fiefs sits in a broker account kept for agents, apart from the accounts you invest in yourself (D-280). So the broker's own records keep agents' money and yours apart too, whatever OpenFief does.

```mermaid
flowchart LR
  subgraph own["Everything you own"]
    direction TB
    def@{ icon: "fief:wall", form: "square", label: "Defensive sleeves:<br/>bonds, core, retirement", pos: "b", h: 40 }
    off@{ icon: "fief:chart", form: "square", label: "Offensive sleeve:<br/>what you put to work", pos: "b", h: 40 }
  end
  subgraph acct["Broker account kept for agents"]
    direction TB
    f1@{ icon: "fief:fief", form: "square", label: "Fief: 5,000 PLN,<br/>one thesis", pos: "b", h: 40 }
    f2@{ icon: "fief:fief", form: "square", label: "Fief: 2,000 PLN,<br/>another thesis", pos: "b", h: 40 }
  end
  a1@{ icon: "fief:agent", form: "square", label: "Its agent", pos: "b", h: 40 }
  a2@{ icon: "fief:agent", form: "square", label: "Its agent", pos: "b", h: 40 }
  off -- "lease" --> f1
  off -- "lease" --> f2
  f1 --- a1
  f2 --- a2
```

## What you sign

A fief starts as a proposal and does nothing until you approve it with your passkey (D-244). This is what the approval covers:

| Part | What it is | Example |
|---|---|---|
| Thesis | The investment idea: a statement, its instruments, a horizon and what would prove it wrong (D-229) | "The next release lifts earnings. Wrong if it slips past 2028." |
| [Lease](glossary.md) | One amount in one currency. The agent can never use more (GR-6, D-236) | 5,000 PLN |
| Scope | What it may buy, the most it may put into one order, and an expiry date (D-240, D-302) | Two listed companies, 2,500 PLN an order, 90 days |
| Rules | A fixed set of checks with your numbers: limit orders only, a price band, orders per hour, minimum liquidity, no leverage (D-242) | A limit within 5% of the last price, 10 orders an hour |
| [Mode](glossary.md) | How much the agent does without you (D-235) | Approve-each |
| Drawdown limit | How far the fief may fall from its best value before it is stopped (D-246) | 20% |

The numbers are what OpenFief enforces, so changing one in the agent's favor takes your passkey again: more money, a more autonomous mode, a looser limit. Lowering the mode or tightening a limit takes one tap (D-244, D-265).

The thesis is your text. The agent can propose a better one, and it changes only when you accept it (D-301). It can't be enforced the way a number can, which is why the limits above never depend on it.

Agent trading is a switch of its own in Settings, off by default. While it is off, no agent is woken and an approved fief doesn't become active (D-212).

## One order, from the agent to your broker

An agent holds no broker credentials and never sends a broker order (D-234). It sends an [intent](glossary.md): what it wants to buy or sell, at which limit price, and why. The order gateway does the rest.

```mermaid
sequenceDiagram
  participant A as Agent
  participant G as Order gateway
  participant L as Budget ledger
  participant Y as You
  participant B as Broker
  A->>G: intent: buy 10 at 48.00, and why
  G->>G: scope and rules
  G->>L: reserve money and fees
  Note over G,L: refused past the lease
  opt approve-each mode
    G->>Y: request to approve
    Y->>G: your passkey
  end
  G->>B: limit order
  B->>G: fill
  G->>L: book the fill
  G->>B: compare the books
  Note over G,B: a difference suspends the fief
```

1. **Scope and rules.** An intent outside the fief's scope is rejected, and so is one a rule denies. Each decision is recorded with the rule that made it (D-240, D-242).
2. **The money is reserved first.** The budget ledger sets the order's cost and fees aside before anyone is asked, so you only ever approve a trade that already fits the lease (D-241).
3. **The mode decides what happens next.** In approve-each mode the order waits for you. A notification carries only a link. You approve in OpenFief's own UI, with a passkey signature bound to that exact order (D-244).
4. **The gateway sends the order** to the broker. A fill is the broker's fact and is always booked (D-247).
5. **The books are compared with the broker** after every fill and on a schedule. A difference nobody can explain suspends the fief (D-247, D-281).

Every step enters an append-only audit log in the same transaction as the change itself (D-250).

## How much the agent does alone

You pick the mode when you approve the fief, and can lower it at any time (D-235).

| Mode | The agent | You |
|---|---|---|
| Draft-only | Writes what it would do. Nothing is placed. | Read it. |
| Manual | Proposes orders. | Place each one yourself at your bank or broker. OpenFief matches it when the statement is imported (D-291). |
| Approve-each | Proposes orders. | Approve each one with your passkey. |
| Autotrade | Places orders inside the lease and the rules. | Read its reviews, and step in when you want. |

Manual is for accounts OpenFief can't trade on. Approve-each and autotrade need an account with a trading connection (D-269).

## When the agent works, and what it tells you

An agent doesn't run all the time. It is woken, does its work and stops. One such run is a [wake](glossary.md) (D-260).

```mermaid
flowchart LR
  ev@{ icon: "fief:clock", form: "square", label: "A schedule, a price move,<br/>news, or you", pos: "b", h: 40 }
  ag@{ icon: "fief:agent", form: "square", label: "The agent wakes: thesis,<br/>last review, notes", pos: "b", h: 40 }
  gw@{ icon: "fief:gate", form: "square", label: "Its intents go<br/>to the gateway", pos: "b", h: 40 }
  rv@{ icon: "fief:statement", form: "square", label: "It writes<br/>its review", pos: "b", h: 40 }
  you@{ icon: "fief:owner", form: "square", label: "You read it,<br/>or talk to it", pos: "b", h: 40 }
  ev --> ag --> gw --> rv --> you
```

What wakes it:

- **Its schedule:** by default once a week for a long-term thesis, and once per trading day after the close for a short-term one.
- **The fief becoming active,** so you see its first plan within minutes of approving.
- **A price move you set,** such as any of its instruments closing more than 5% from the day before (D-304).
- **News of a kind you set:** results, guidance, or another event that matters for the company. A separate reader model turns public text into short typed notes, and the agent gets those notes, never the raw text (D-258).
- **You,** by opening a conversation with it (D-299).

Event wakes are capped per day, three by default, so a noisy day can't run up a bill.

Every wake ends with a [review](glossary.md): whether the thesis still holds, what changed, what the fief holds and why, and what the agent intends next (D-298). The fief's page shows the latest review under the thesis, next to OpenFief's own records of holdings, orders and results as they stood when the review was written (D-320). A review that says one thing where the records say another shows.

You can ask the agent why, and push back. A conversation changes nothing by itself: an order it leads to follows the fief's mode and rules like any other, and a better thesis is yours to accept (D-299, D-301).

## What an agent can see

An agent sees its own fief, its thesis and public data. It never sees your whole portfolio or another fief (D-253).

It runs as a [plugin](concepts/plugins.md) in its own sandbox and reaches the internet only through an [allow-list](concepts/egress.md). An agent you bring yourself can ask for open web access; that is a permission of its own, off until you turn it on (D-264). You choose which [model](concepts/models.md) sees which kind of data (D-206).

## Stopping it

Three things stop a fief. None of them sells anything by itself.

- **You kill it,** for one agent, one sleeve or everything. Working orders are cancelled and the fiefs are suspended. The kill stands until you clear it (D-245, D-275).
- **The drawdown limit is reached** (D-246).
- **The books and the broker disagree,** or a fill takes the fief past its lease (D-247).

A suspended fief keeps what it holds, takes no new intents, and returns to work only when you approve it again. Selling what it holds is a separate action you confirm (D-239, D-245).

```mermaid
stateDiagram-v2
  [*] --> proposed
  proposed --> approved: you approve with your passkey
  approved --> active: the lease is opened
  active --> suspended: a kill, the drawdown limit, or the books don't match
  suspended --> active: you approve it again
  active --> closed: holdings sold, money returned
  suspended --> closed: holdings sold, money returned
  active --> revoked: you revoke it
  suspended --> revoked: you revoke it
  closed --> [*]
  revoked --> [*]
```

## What runs today

The tracker, milestone M0, is built and released as alphas. The control plane on this page is milestone M1 and is being built now. On a demo it runs from the proposal to the kill: you propose a fief and approve it with your passkey, its agent wakes and sends orders, the gateway checks each and places it at a simulated broker, and what fills is booked to the fief. The agent is a script, with no model, and trades made-up instruments (D-263, D-305). On the public demo every visitor can read its fief and change nothing (D-300).

There is no connection to a real broker yet. Agents are off by default, and an ordinary install wakes none, also with agents turned on in Settings: they need trading, which is off there and which the simulated broker refuses outside a demo. Conversations with an agent and wake settings aren't built. Agents driven by a model come in M2, and the first small fief with real money in M3 (D-232). Nothing here is ready for real money, and none of it is investment advice.

For the details as built, read [Fiefs and execution](concepts/fiefs.md), [Wakes](concepts/wakes.md), the approvals in [Identity](concepts/identity.md#approvals) and [Draft theses](concepts/thesis.md). The decisions are in [section 4 of the design](DESIGN.md#4-control-plane-and-agents), and the [status page](/status/) shows which of them have code and tests behind them.

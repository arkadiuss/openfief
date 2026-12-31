---
title: OpenFief
description: An open-source, self-hosted portfolio tracker that lets AI agents invest a fixed slice of your money. Each agent gets a budget it can't exceed and you can take back, with limits enforced by code outside the model.
eyebrow: Open source · self-hosted · your brokers, your rules
lede: "OpenFief tracks everything you own across brokers, then lets AI agents invest a slice of it. Each agent gets a fief: a budget for one investment idea that it can't exceed and that you can take back at any time. Code and a separate broker account enforce the limits, never a prompt."
features:
  - title: Limits live outside the model
    icon: fief
    text: An order gateway, a budget ledger, fixed rules and a separate broker account enforce each agent's budget. A bad prompt or a poisoned news article can't talk its way past code.
  - title: You decide how much it does alone
    icon: phone
    text: An agent can only draft, wait for your approval of each order, or trade alone inside its budget. Approvals take your passkey. One kill switch stops an agent or all of them, and sells nothing by itself.
  - title: One view of everything you own
    icon: chart
    text: Brokers, statement files and treasury bonds in one place, valued for every day. The record is a double-entry, append-only ledger, and your own scripts read it through the same API the UI uses.
  - title: Your data stays on your hardware
    icon: cluster
    text: OpenFief runs on a machine you control. Your full holdings never leave it. A cloud model sees only what you allow, and an agent sees only its own fief.
  - title: Every plugin is walled in
    icon: wall
    text: Agents, connectors and views are plugins. Each runs in its own sandbox with only the permissions you granted, reaches the internet only through an allow-list, and is deployed only if its image is signed.
  - title: Polish investors first
    icon: bond
    text: Interactive Brokers, XTB statements and treasury bonds valued from their terms and official inflation data, with Polish tax rules in a swappable jurisdiction pack.
stage: "OpenFief is an alpha. The tracker, M0, is built and released, with Polish broker and treasury bond imports. The control plane for agents, M1, is being built now: a scripted agent trades with a simulated broker, on the demo only. Nothing here is ready for real money yet."
milestones:
  - name: M0
    title: Tracker
    text: Imports, the ledger, valuations, the read API, the built-in UI and isolated plugins. Built.
  - name: M1
    title: Control plane
    text: Leases, the order gateway, approvals and the kill switch, proven by a scripted agent on a simulated broker.
    now: true
  - name: M2
    title: Agents
    text: Thesis agents as plugins, each with its own fief and models.
  - name: M3
    title: A live fief
    text: The first small lease trading real money.
help: The design is public, with every decision numbered and every proposal open to critique. The most useful input now is a hard look at [the security model](../../docs/DESIGN.md#37-security-tracking-and-imports), and experience with the Interactive Brokers API or its linked accounts as a Polish resident. Start with the [introduction](../../docs/OVERVIEW.md), then [how agents trade](../../docs/agents.md) and [how it works](../../docs/architecture.md).
---

## How an agent trades

An agent never touches your broker. It proposes, and OpenFief's own code checks, asks and executes. One agent, start to finish:

1. **Give an idea a fief.** "Company X is undervalued; three-year horizon." You sign a budget of 5,000 PLN, what it may buy, and how much it may do alone. The agent sees its thesis, public data and its own fief, nothing else.
2. **It proposes a trade:** a limit order, its reasoning, and what would prove the thesis wrong. The gateway checks it against the budget and your rules, and sets the money aside.
3. **You approve it on your phone,** with your passkey, or let it trade alone once you trust it. The order goes to a separate broker account that holds only money set aside for agents.
4. **It tells you where it stands.** After every run the agent writes a review: does the thesis still hold, what changed, what it intends next. You can ask it why, and push back.
5. **Pull the kill switch** if something looks off. Its open orders are cancelled, it can place no more, and the rest of your portfolio is untouched.

```mermaid
flowchart LR
  A@{ icon: "fief:agent", form: "square", label: "Agent,<br/>one thesis", pos: "b", h: 40 }
  G@{ icon: "fief:gate", form: "square", label: "Order gateway:<br/>lease and rules", pos: "b", h: 40 }
  P@{ icon: "fief:phone", form: "square", label: "Your phone", pos: "b", h: 40 }
  B@{ icon: "fief:institution", form: "square", label: "Separate<br/>broker account", pos: "b", h: 40 }
  K@{ icon: "fief:killswitch", form: "square", label: "Kill switch", pos: "b", h: 40 }
  A -- "trade proposal" --> G
  G -- "approval request" --> P
  P -- "approve" --> G
  G -- "order" --> B
  K -. "cancel and suspend" .-> G
```

[How agents trade](../../docs/agents.md) follows one fief in detail. The tracker runs today; this side is being built in the open, and so far trades only with a simulated broker, on the demo.

## What it tracks

Before an agent can have a slice, OpenFief has to know the whole. Statements, prices and rates come in through connectors. The core keeps the record: an append-only ledger and a valuation of every holding on every day. Views show it, and your own scripts read it through the same read-only API. Each plugin runs walled off, with only the permissions you granted, and reaches the internet only through a proxy that knows which hosts it may call.

```mermaid
flowchart LR
  inst@{ icon: "fief:institution", form: "square", label: "Brokers, NBP, GUS,<br/>market data", pos: "b", h: 40 }
  subgraph cluster["Your Kubernetes cluster"]
    direction LR
    egress@{ icon: "fief:egress", form: "square", label: "Egress proxy", pos: "b", h: 40 }
    conn@{ icon: "fief:connector", form: "square", label: "Connectors", pos: "b", h: 40 }
    core@{ icon: "fief:gate", form: "square", label: "Core: ledger,<br/>valuations, read API", pos: "b", h: 40 }
    db@{ icon: "fief:database", form: "square", label: "PostgreSQL", pos: "b", h: 40 }
    views@{ icon: "fief:view", form: "square", label: "Views: built-in UI,<br/>Ghostfolio", pos: "b", h: 40 }
  end
  you@{ icon: "fief:owner", form: "square", label: "You", pos: "b", h: 40 }
  scripts@{ icon: "fief:script", form: "square", label: "Your scripts", pos: "b", h: 40 }
  inst -- "statements,<br/>prices" --> egress --> conn
  conn -- "transactions" --> core
  core --- db
  core -- "read API" --> views
  views -- "pages" --> you
  core -- "read API" --> scripts
```

[See how the parts fit together](../../docs/architecture.md), or [take the tour](../../docs/quickstart.md) of a running OpenFief.

## Build on it

OpenFief is a platform before it is an app: everything outside the core is a plugin. Connectors bring data in, views show it, and agents trade inside their fief. A plugin is a container image whose signed manifest says what it needs: which hosts it calls, which Secrets it reads, what it may do. You approve exactly that, and the operator enforces it.

```mermaid
flowchart LR
  code@{ icon: "fief:script", form: "square", label: "Write it<br/>on the Go SDK", pos: "b", h: 40 }
  image@{ icon: "fief:seal", form: "square", label: "Sign the image<br/>and its manifest", pos: "b", h: 40 }
  owner@{ icon: "fief:owner", form: "square", label: "The owner approves<br/>its grant", pos: "b", h: 40 }
  op@{ icon: "fief:operator", form: "square", label: "The operator runs it,<br/>isolated", pos: "b", h: 40 }
  core@{ icon: "fief:gate", form: "square", label: "The core calls it", pos: "b", h: 40 }
  code --> image --> owner --> op --> core
```

[Build a plugin](../../docs/guides/build-a-plugin.md) walks through a real connector, from its manifest to its signature.

## Why a fief

In medieval Europe, a lord granted a vassal a fief: land to run as the vassal saw fit, held on conditions, and taken back when they broke. The vassal ruled the fief, never the kingdom. OpenFief makes the same deal with software agents, and writes the conditions in code.

Our mascot keeps the gate. Kasztan is a żubr, the bison of Białowieża, a royal forest whose bison Polish kings put under crown protection in the 16th century: a creature living inside a guarded domain, under rules it can't argue with. His name is the *kasztelan*, the castellan who kept a castle for the crown, and *kasztan*, the chestnut of his coat.

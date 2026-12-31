# OpenFief

**Give your AI agents a fief, not the kingdom.**

## The problem

AI agents are getting good at reading filings, following news and arguing an investment case. Letting one trade on your brokerage account is a different matter. A bad prompt, a poisoned news article or a model bug can spend money you never meant to risk, and that has already happened to agents controlling crypto wallets.

The tools are split. Portfolio trackers show what you own. Agent frameworks analyse stocks. Nothing in between gives an agent a fixed slice of capital and enforces that limit outside the model. And if you hold assets at several brokers plus Polish treasury bonds, just seeing everything in one place is a chore.

## What OpenFief is

An open-source system you host yourself, with two jobs:

1. **Portfolio tracker.** Pulls holdings from your brokers and statement files into one view, with an API (application programming interface) and a few charts.
2. **Orchestrator for AI investment agents.** Runs the agents you pick and gives each a *fief*: a budget for one investment idea, carved out of the riskier part of your portfolio, that the agent can't exceed and you can take back. An order gateway, a budget ledger, fixed rules and a separate broker account enforce the limit. The agent cannot talk its way past them.

Agents are plugins, written by you or by others. OpenFief runs and constrains them.

## How it looks

A walkthrough for one user. The first two steps run today. Steps 4 to 6 and 8 run on a demo only, with a scripted agent and a simulated broker. The rest is being built ([status](#status-and-how-to-help)):

1. **Connect brokers.** Interactive Brokers through its official interfaces, XTB (a Polish broker) through statement files, treasury bonds valued from their terms and official inflation data.
2. **One dashboard.** All accounts consolidated, with charts and an API for your own scripts.
3. **Model portfolio.** You set a target allocation. A model running on your own machine summarizes drift and suggests adjustments. Your full holdings never leave your hardware.
4. **Give an idea a fief.** "Company X is undervalued; three-year horizon." You sign a budget of 5,000 PLN (Polish złoty), what the agent may buy, and how much it may do alone. It may use a cloud model for research, but it sees only its thesis, public data and its own fief.
5. **The agent proposes a trade:** a limit order, its reasoning, and what would prove the thesis wrong. The gateway checks it against the budget and your rules.
6. **Approve it on your phone,** with your passkey, or let the agent trade alone inside its budget once you trust it. The order goes to a separate broker account holding only money set aside for agents.
7. **Read where it stands.** After every run the agent writes a review: whether the thesis still holds, what changed and what it intends next. You can ask it why, and push back.
8. **Pull the kill switch** if something looks off. The agent's open orders are cancelled and it can place no more. The rest of your portfolio is untouched.

```mermaid
flowchart LR
  A@{ icon: "fief:agent", form: "square", label: "Thesis agent", pos: "b", h: 40 }
  G@{ icon: "fief:gate", form: "square", label: "OpenFief gateway<br/>lease and rules check", pos: "b", h: 40 }
  P@{ icon: "fief:phone", form: "square", label: "Your phone", pos: "b", h: 40 }
  B@{ icon: "fief:institution", form: "square", label: "Separate<br/>broker account", pos: "b", h: 40 }
  K@{ icon: "fief:killswitch", form: "square", label: "Kill switch", pos: "b", h: 40 }
  A -- "trade proposal" --> G
  G -- "approval request" --> P
  P -- "approve" --> G
  G -- "order" --> B
  K -. "cancel and suspend" .-> G
```

## What makes it different

- **Limits live outside the model.** Code and broker account separation enforce the lease, not a prompt.
- **You choose which model sees what.** A local model for your full holdings; cloud models only for what you allow.
- **Bring your own agents, models and brokers.** Agents, model providers, connectors and tax rules are all plugins.
- **Polish investors first.** XTB, Interactive Brokers, treasury bonds and Polish tax rules (such as the PIT-38 capital-gains return) in a swappable jurisdiction pack.
- **Fully open source and self-hosted.**

## What it is not

- **Not a robo-advisor.** You choose the strategy, the agents and the limits.
- **Not a hosted trading service.** Agents trade only your own accounts, on your own machines. A hosted version may come later; the current proposal limits it to tracking and analytics.
- **Not investment advice.** You use it at your own risk.

## Where to go next

- [How agents trade](agents.md): one fief from the idea to a trade, and where you stay in control.
- [Quickstart](quickstart.md): a tour of the public demo, with synthetic data.
- [How it works](architecture.md): the parts and how they fit together.
- [Build a plugin](guides/build-a-plugin.md): write a connector or a view of your own.

## Status and how to help

OpenFief is an alpha, built in the open. Milestone M0, the tracker, is built and released: the core with its ledger, valuations and read API, the plugin operator and egress proxy, the built-in UI and connectors for Interactive Brokers, treasury bonds, end-of-day prices and NBP exchange rates run on the [demo](https://demo.openfief.dev). Milestone M1, the control plane for agents, is being built now: a scripted agent, with no model, trades inside an approved fief with a simulated broker, on a demo only. There is no connection to a real broker yet, agents are off by default, and an ordinary install starts none. Agents driven by a model and the first small real-money fief come after M1. The [status page](https://openfief.dev/docs/status/) tracks every decision. Useful now:

- Critique of the security model, especially the lease guarantees.
- Experience with the Interactive Brokers API or its linked accounts as a Polish resident.
- Polish tax tooling and treasury bond valuation.
- Agent authors who want to plug in.
- A legal view on Polish and EU rules for automated trading software.

Open an issue at github.com/arkadiuss/openfief.

What is decided: [DESIGN.md](DESIGN.md). What is only proposed: [proposals/](proposals/).

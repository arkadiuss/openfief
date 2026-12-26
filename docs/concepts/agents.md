---
title: Agents
description: What an agent plugin is, the contract between it and the core, what it is told and what it never is, and the Go SDK for writing and testing one.
covers:
  - proto/openfief/agent/**
  - sdk/go/gen/openfief/agent/**
  - sdk/go/openfief/agent*.go
  - sdk/go/openfief/agenttest/**
  - internal/plugins/agent.go
---

An [agent](../glossary.md) is a [plugin](plugins.md) that works on one [thesis](thesis.md) with one [fief](fiefs.md). The core wakes it, it looks at its fief, and it asks to trade by sending [intents](../glossary.md), which the order gateway checks before anything becomes an order. This page explains the contract between the two and the SDK that hides most of it from an agent's author. [Wakes](wakes.md) covers when an agent is woken, and [Fiefs](fiefs.md) what bounds its trades.

## Concepts

**One way out.** A program that decides by a language model can be talked into things. So no rule relies on the agent: they are all enforced by the core, between the agent and the broker, where the agent can't reach them (D-240). That only works while the core is the agent's one way out of its pod. An agent's manifest may therefore ask for no [egress host](../glossary.md), no [in-cluster service](../glossary.md) and no Secret, for no other [capability](../glossary.md), and never for the [data tier](../glossary.md) of the whole portfolio (D-206). It isn't a matter of what the owner grants: such a manifest is invalid.

**Two services.** The [agent contract](../glossary.md) has one service on each side. The agent serves `AgentService`, with which the core wakes and stops it. The core serves `AgentToolsService`, with which the agent reads its fief and trades. Each side proves who it is with a short-lived token, as for every plugin ([Plugins](plugins.md#concepts)).

**An agent names no fief.** Every call to the core carries the ID of the [wake](../glossary.md) it is made in and nothing else about the caller. The core knows from the plugin's identity which fief it is, so an agent has no way to ask about another one. A wake ID that isn't its own is refused in the same words as one that never existed.

**Every limit is open to it.** An agent may read each limit the owner set for its fief: the instruments, the sides, the most one buy may be worth, the expiry, the price band, the rate limit, the least turnover, the drawdown limit and, when gains raise the lease, how far they may (D-237). Knowing them changes nothing about whether they hold. It spares the agent from guessing at them with intents that are rejected.

**What it is never told.** The contract has no field for the broker or the account behind the gateway (D-300), for another fief, or for the owner's own sales. It has no broker IDs either: an agent knows its orders by its own intents.

**What it is told of a stop.** An agent is told of a kill and of a suspension (D-260), each as an event of its own at its next wake. The contract keeps that to the least an agent needs: it doesn't say how far a kill reached, which limit or breach suspended the fief, or any figure of it. An intent that ended because its fief was stopped says only that (`INTENT_END_REASON_FIEF_STOPPED`), since the gateway ends intents the same way for both.

**An intent is always a limit order.** `limit_price` is required. An intent without one, which is what a market order would be, is refused as invalid before any rule looks at it.

## How it works

```mermaid
sequenceDiagram
  participant C as Core
  participant A as Agent
  C->>A: AgentService.Wake(wake_id)
  A->>C: AgentToolsService.GetWake
  C-->>A: why, what happened since, until when
  A-->>C: WakeResponse: awake
  A->>C: GetFief, GetThesis, ListPrices
  A->>C: SubmitIntent
  C-->>A: the intent with the rules' verdict, or a refusal
  A-->>C: the stream ends: done, or failed
```

### A wake

`Wake` stays open for as long as the agent works. The agent reads the wake from the core first, and only then says that it is awake. This makes a call that arrives late harmless: when the wake was stopped or replaced meanwhile, the core refuses the read and nothing starts. The core counts a failure against the agent only from the moment it was awake ([Wakes](wakes.md#concepts)). A stream that ends without an error is a wake that is done, and any other end is one that failed. An agent whose stream breaks stops working, since nobody listens any more.

An agent that couldn't read its wake answers `ABORTED`, and one that already works on a wake `FAILED_PRECONDITION`.

`Stop` answers once nothing of the wake runs any more, and succeeds for a wake that doesn't run. So the core can repeat it until it gets an answer.

### What a refused call says

The core tells the fief's own agent why it may not call now, as a `CallRefusal` in the error's details: the wake is over, agents are off, a kill stands or came during the wake, or the fief isn't active. Anyone else gets `PERMISSION_DENIED` with one text for every reason. The comment at the top of [agent.proto](../../proto/openfief/agent/v1/agent.proto) lists the codes.

An intent has two kinds of "no", and they are answers rather than errors:

| Answer | What it means | What is kept |
|---|---|---|
| `INTENT_STATUS_REJECTED` | The intent was well-formed and a rule denied it. `denied_by` names the rules. | The intent with its decision |
| `IntentRefusal` | It wasn't taken: malformed, its ID is taken, the fief takes none now, the rate limit, or it can't be checked. | Nothing |

The agent picks the ID of each intent, unique in its fief. If an answer gets lost, it sends the intent again under the same ID: either the first never arrived, and this one is taken, or the answer is `INTENT_REFUSAL_ID_TAKEN` and nothing is bought twice. The ID has a small alphabet (lower-case letters, digits and `-`, at most 64), because the owner's pages show it.

### The capability

`agent` is a [capability](../glossary.md) like `connector`. [agent.go](../../internal/plugins/agent.go) holds what is special about it, checked twice:

- `Manifest.Validate` refuses a manifest that asks for what no agent may have, so neither the CLI nor the operator takes it.
- `Compile` looks at the finished [workload](../glossary.md) of an agent and fails if it reaches anything but the core or mounts a Secret. No valid manifest leads there; the check is for a way out that someone adds to plugins later.

The install screen says what an agent will be told and may do.

### Writing an agent in Go

`ServeAgent` ([agent.go](../../sdk/go/openfief/agent.go)) is an agent's whole serving side. Its author writes one function, a `WakeFunc`, which gets a `Wake` with a method for each call of the core's service:

```go
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	if err := openfief.ServeAgent(ctx, work); err != nil {
		os.Exit(1)
	}
}

func work(ctx context.Context, w *openfief.Wake) error {
	fief, err := w.Fief(ctx)
	if err != nil {
		return err
	}
	// decide, then w.Submit(ctx, &openfief.NewIntent{...})
	return nil
}
```

- It runs one wake at a time and refuses a second.
- The function's context ends when the core stops the wake, when the wake's time is up, when the stream breaks and when the pod shuts down.
- A function that hasn't returned 10 seconds after its context ended, for any of those reasons, takes the process with it. A stopped agent must not go on, and one that hangs would refuse every later wake. Only the end of the process makes sure of both. The kubelet starts it again, with no wake.
- What the function's error or panic says goes nowhere. The core gets "the wake failed", and the log the kind of error, because the text could quote the owner's data (GR-12).

### Testing an agent

[agenttest](../../sdk/go/openfief/agenttest/agenttest.go) has a `Core` that stands in for the real one on both sides of the contract. A test gives it a fief, a thesis, prices and a function for the rules' verdict, and lets it wake the agent with `Run`. It then looks at what the agent sent (`Sent`). `Core` refuses an intent whose shape the contract doesn't allow, or whose limit price isn't in the lease's currency, so such a mistake shows in the agent's own tests. It knows none of the fief's rules.

## Decisions

- **D-206** (part) No agent asks for the tier of the whole portfolio.
- **D-240** (part) An agent reaches the core alone, and names no fief.
- **D-253** (part) An agent is a plugin of one capability with a contract of its own.
- **D-283** (part) An agent can withdraw an intent.
- **D-300** (part) The contract doesn't say which broker is behind it.

## Verification

| Behavior | Tests | Requirement |
|---|---|---|
| An agent's manifest that asks for a host, an in-cluster service, a Secret, another capability or tier T0 is refused; an agent's workload, NetworkPolicy and pod reach the core's plugin port alone, whatever the grant approves | [agent_test.go](../../internal/plugins/agent_test.go), [agent_compile_test.go](../../internal/plugins/agent_compile_test.go), [operator/agent_test.go](../../internal/plugins/operator/agent_test.go) | REQ-plugins-agent-reaches-core-only |
| The install and an upgrade say what an agent is told and may do | [cli/agent_test.go](../../internal/plugins/cli/agent_test.go): `TestRenderAgent` | REQ-plugins-cli-agent-shown |
| `ServeAgent`'s server takes calls from the core alone, starts nothing it couldn't read, runs one wake at a time and ends it on a stop, a broken stream or its time; a wake that goes on after a stop, its time or a broken stream ends the process; no text of the agent's leaves it | [agent_test.go](../../sdk/go/openfief/agent_test.go), [agent_exit_test.go](../../sdk/go/openfief/agent_exit_test.go), [agent_timeout_test.go](../../sdk/go/openfief/agent_timeout_test.go) | REQ-sdk-go-serve-agent |
| `agenttest.Core` refuses what the contract doesn't allow | [agenttest_test.go](../../sdk/go/openfief/agenttest/agenttest_test.go) | REQ-sdk-go-agenttest |

## Not built yet

- The core's side. Nothing serves `AgentToolsService` and nothing calls an agent, so an installed agent sits idle.
- Any agent: there is no agent plugin yet, not even a scripted one.
- An agent's model. An agent that thinks needs the core to pass its calls to a [model provider](models.md) (D-254), which has no part of the contract yet.
- Reviews, conversations, notes, wake settings and requests for one-off wakes (D-305).
- What sets the scripted agent apart from any other, which has to pass the agent eval before it trades (D-256).

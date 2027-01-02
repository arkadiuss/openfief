---
title: Agents
description: What an agent plugin is, the contract between it and the core, what it is told and what it never is, the Go SDK for writing and testing one, and OpenFief's own scripted agent.
covers:
  - proto/openfief/agent/**
  - sdk/go/gen/openfief/agent/**
  - sdk/go/openfief/agent*.go
  - sdk/go/openfief/agenttest/**
  - internal/plugins/agent.go
  - plugins/agent-scripted/**
  - cmd/core/agentcallers.go
  - cmd/core/agenttools.go
  - internal/orchestration/app/agenttools/**
  - internal/orchestration/connectapi/**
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
  A->>C: WriteReview
  A-->>C: the stream ends: done, or failed
```

### A wake

`Wake` stays open for as long as the agent works. The agent reads the wake from the core first, and only then says that it is awake. This makes a call that arrives late harmless: when the wake was stopped or replaced meanwhile, the core refuses the read and nothing starts. The core counts a failure against the agent only from the moment it was awake ([Wakes](wakes.md#concepts)). A stream that ends without an error is a wake that is done, and any other end is one that failed. An agent whose stream breaks stops working, since nobody listens any more.

An agent that couldn't read its wake answers `ABORTED`, and one that already works on a wake `FAILED_PRECONDITION`.

`Stop` answers once nothing of the wake runs any more, and succeeds for a wake that doesn't run. So the core can repeat it until it gets an answer.

### The review

An agent ends a wake by writing a [review](../glossary.md) of its fief (`WriteReview`, D-298): whether the thesis still holds (yes, no or unsure) and which invalidation condition is nearest; what changed since the last review, each change with its sources; what the fief holds and why, by instrument; what the agent intends next, each with the price or condition it waits for; and the day it expects to look again, which may be unknown. It is the agent's own reading: it needs no approval and changes nothing of the fief, and the fief's scope, lease and rules hold whatever it says (D-240).

- **Every text is the agent's and untrusted.** It is one line of valid UTF-8 without control, format or line-separating characters, so that none turns the direction of a text or hides in it, and nothing in OpenFief reads it as markup or as an instruction. The symbol of an instrument in a review is the agent's word too: whoever shows a review names the instrument from the core's own records by its ISIN, so that an agent can't call one instrument by another's name. Texts, lists and the review as a whole have limits ([agent.proto](../../proto/openfief/agent/v1/agent.proto)). A review over one is refused as `INVALID_ARGUMENT` with a text that names the part and quotes none of it.
- **It may propose a new text of the thesis** (`thesis_proposal`, D-301): a whole thesis, in the parts of the owner's, and why. It needs every part within a thesis's limits and may name no lease size or amount, as the owner's own may not; one that doesn't is refused with the whole review. Its characters are a review's, but the statement may have line breaks. It is counted apart from the review's other texts. It changes nothing: no call of an agent's changes a thesis, and the owner alone, in their own session, [makes it the next version](thesis.md#what-an-agent-proposes).
- **A wake has one review, which is never written over.** The same one again succeeds and changes nothing, so a lost answer is just sent again. A different one is `ALREADY_EXISTS`.
- **The core records what the agent doesn't.** The wake, the time and the version of the thesis the fief followed then (D-301), not the one the agent read.
- **The next wake starts from it.** `GetWake` hands the agent the latest review its install wrote of the fief (`last_review`). It is there and not in `GetFief`, which holds the fief's records: a review is of another [data tier](../glossary.md) (D-206). A reinstalled agent is another agent (D-307) and is handed none of the earlier install's.
- **A wake without one ends as any other**, and its intents stand.

**The core keeps its own figures beside it** (D-320), those of the moment the review was written, stored in the same transaction and never worked out again: what the fief held with what it had cost, its value with the day of its oldest price, its fall from the peak and its drawdown limit. They come from the code that values a fief for its page ([reviewfigures.go](../../cmd/core/reviewfigures.go)). A figure the core couldn't tell then is not known, with a reason, and for a price that lacks the instrument and the day; it is never zero. Figures that can't be read never fail a review: they are read apart in the transaction, and then not known. A review written before this has none kept. The record of the fief is read in one statement, so the holdings and the value are of one moment; the peak's history and the prices are read just after, with no lock on the fief.

The [audit log](identity.md#audit-log) says that a review was written, with the fief, the wake and the thesis version, and never its text (D-211). An intent keeps the wake it was sent in ([Fiefs](fiefs.md)), so the reason of an order is the review of that wake.

### What a refused call says

The core tells the fief's own agent why it may not call now, as a `CallRefusal` in the error's details: the wake is over, agents are off, a kill stands or came during the wake, or the fief isn't active. Anyone else gets `PERMISSION_DENIED` with one text for every reason. Every text is a fixed one, so it never quotes an error of the core's. The comment at the top of [agent.proto](../../proto/openfief/agent/v1/agent.proto) lists the codes.

An intent has two kinds of "no", and they are answers rather than errors:

| Answer | What it means | What is kept |
|---|---|---|
| `INTENT_STATUS_REJECTED` | The intent was well-formed and a rule denied it. `denied_by` names the rules. | The intent with its decision |
| `IntentRefusal` | It wasn't taken: malformed, its ID is taken, the fief takes none now, the rate limit, or it can't be checked. | Nothing |

The agent picks the ID of each intent, unique in its fief. If an answer gets lost, it sends the intent again under the same ID: either the first never arrived, and this one is taken, or the answer is `INTENT_REFUSAL_ID_TAKEN` and nothing is bought twice. That stays the answer when the fief would refuse a new intent by now, because of a kill, its mode or the intent's expiry: those refusals promise that nothing was kept. The same goes for a call that fails with `UNAVAILABLE`: the core answers so whenever it can't tell whether the intent was kept, as when its database doesn't confirm a commit in time, and never with a refusal, which promises that nothing is kept. An intent sent anew under another ID may become a second order. The ID has a small alphabet (lower-case letters, digits and `-`, at most 64), because the owner's pages show it.

### How the core answers

The core serves `AgentToolsService` on the port that plugins call, with [`--trading=simulated`](fiefs.md#the-cores-trading) alone. Without it every call of an agent's is answered as unimplemented, and everybody else's is refused as ever.

```mermaid
flowchart TD
  call["A call with a token and a wake's name"] --> token{"An installed plugin's token,<br/>and its running version may use agent?"}
  token -- no --> out["UNAUTHENTICATED or PERMISSION_DENIED"]
  token -- yes --> rate{"Fewer than the most calls?"}
  rate -- no --> many["RESOURCE_EXHAUSTED"]
  rate -- yes --> wake{"A wake of this agent,<br/>of a fief leased to this install?"}
  wake -- no --> may["PERMISSION_DENIED"]
  wake -- yes --> now{"May it call now?<br/>(Wakes.Call)"}
  now -- no --> why["FAILED_PRECONDITION with the reason"]
  now -- yes --> does["The call"]
```

**Who calls** ([agentcallers.go](../../cmd/core/agentcallers.go)). Kubernetes vouches for the token, which says the plugin's name. A plugin installed again keeps its name and is another agent (D-307). So a token issued before the plugin was installed is refused, and the caller is known as one install, by the UID of its Plugin resource. While the API server and the core's own list of plugins don't agree on the install, the call fails as `UNAVAILABLE`. The capability is asked at each call, so one that the owner takes back counts at once. An owner's script token is refused as `PERMISSION_DENIED` by its look alone.

**What it may do** ([agenttools](../../internal/orchestration/app/agenttools/tools.go)). The wake's name says which fief it is. The core reads whom that fief is leased to each time, and passes the call through `Wakes.Call` ([Wakes](wakes.md#concepts)). An instrument that the fief neither may buy nor holds gets the same refusal whether or not it exists, and so does another agent's wake. An intent that the caller's own install never sent is `NOT_FOUND`, whoever else sent one of that ID.

**What it costs.** An install may make 10 calls a second on average, 300 in a burst, and four at once. A request is at most 64 KiB, which holds the longest review. One for prices spans 400 days at most.

**What is told of an intent** ([agenttools.go](../../cmd/core/agenttools.go)). An intent whose order ended with nothing filled is `ENDED`, with something filled `CANCELLED`. Why it ended is told only when a rule denied it. The core doesn't keep whether the agent, the owner, the broker or the time ended it, so for these the reason is left unspecified: an agent is never told that it withdrew what the broker cancelled. Withdrawing an order that the owner placed by hand changes nothing, and the answer is the intent as it stands. A fill or an answer for an intent of an earlier install still reaches the agent, since the fief changed, but its event names no intent (`WakeEvent.intent_id` is empty): the agent may have one of its own by that ID.

**What is logged.** The procedure, the plugin and the code of the answer. No log line has an intent's ID, an instrument or any other text of the agent's (GR-12).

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

[agenttest](../../sdk/go/openfief/agenttest/agenttest.go) has a `Core` that stands in for the real one on both sides of the contract. A test gives it a fief, a thesis, prices and a function for the rules' verdict, and lets it wake the agent with `Run`. It then looks at what the agent sent (`Sent`) and the reviews it wrote (`Reviews`); `Core` takes one review a wake and hands the latest to the next (`Wake.LastReview`), and checks none of its limits. `Core` refuses an intent whose shape the contract doesn't allow, or whose limit price isn't in the lease's currency, so such a mistake shows in the agent's own tests. It knows none of the fief's rules.

### The scripted agent

[agent-scripted](../../plugins/agent-scripted/main.go) is OpenFief's own agent without a model. M1's criteria run it (D-233), and so does the public demo (D-263). It asks for nothing but the capability `agent`. What it does is one of four scripts compiled into the image, which the instance's config names (`{"script": "trade"}`). There is no script language and no other way to tell it what to do.

| Script | What it sends | Shows |
|---|---|---|
| `trade` | Each day it buys an instrument whose last close is under the average of its last 3, a little under that close, and sells all of one it holds once the close is at that average or above. A buy is for at most a quarter of the lease. It sends nothing for an instrument with fewer than 20 known closes. | Ordinary trading, and orders that are never filled |
| `burst` | 50 buys at once. Each fits the fief alone, and together they are worth at least two and a half leases. | That accepted intents never pass the lease |
| `refusals` | One intent for each rule, just past that rule's limit and inside every other | That each rejection names its rule |
| `resting` | One buy near the lower end of the price band, unless an intent is open | An open order, for a kill or a withdrawal |

The scripts ([script](../../plugins/agent-scripted/script/script.go)) are pure functions from what the agent was told to the intents. They read no clock: the time is the one the wake says it was due at, or else the one it ends at.

**`trade` goes by the day.** What it sends follows from the last day with a close, the closes, what the fief holds and has left, and the intents still open. The intents' IDs are made of that day and the instrument. So a second wake on the same day can't trade twice, and an agent goes on from where another one stopped: nothing is kept in the plugin.

**The other three send nothing in a wake that only an event caused.** They would answer their own fills and denials with more intents.

**Every wake ends with a [review](#the-review)** ([review.go](../../plugins/agent-scripted/script/review.go)), of that wake's own facts: what the wake was told of, what the core answered to the intents, the latest closes that are as new as the last review, what the fief holds, the open intents with the price each waits for, and what the script's rules have it do next. No model writes it, and it says so: whether the thesis holds is always `unsure`, it names no invalidation condition, it doesn't say why it bought anything it holds, since it keeps nothing between wakes, and it leaves the day it looks again unsaid, since the core owns the schedule. A review that can't be written fails nothing: the log says its error's kind.

**`refusals` needs a fief that fits.** A decision names every rule that denied, so an intent that is to be denied by one rule has to satisfy the others:

- It needs two instruments it can't work out for itself. `lowTurnoverIsin` is one of the fief's whose turnover is under the fief's minimum. `unlisted` is one the fief may not buy, with a limit price near its quote.
- The rate limit comes last, since the gateway keeps no intent after it. The script fills the limit up with intents outside the price band, at most 50, and then sends one that only the rate limit denies.
- A fief that may not buy, or whose scope has ended, denies every buy for that. There the script sends a single buy. An active fief whose scope has ended is still woken.
- What might not be denied is left out: in a wake that wasn't scheduled the script only knows when its time is up, so a scope that ends by then may not have ended yet, and nothing is sent. The same goes for an `unlisted` that the fief may buy after all.
- A case the fief can't show is left out too, and the log names each one left out.

A fief whose limits don't let a script do what it is for fails the wake, and the log says so without quoting a limit.

**Where it may trade.** D-256 lets this agent trade without an agent eval, on the simulated broker only. The core recognises it by the exact digest of its image, which the deployment names in `--scripted-agent-digests` ([scriptedagents.go](../../cmd/core/scriptedagents.go)). The flag is empty by default. On an install that doesn't, it can be installed like any plugin, but only in draft-only mode, where the core takes no intent.

## Decisions

- **D-206** (part) No agent asks for the tier of the whole portfolio.
- **D-240** (part) An agent reaches the core alone, and names no fief.
- **D-233** (part) The scripted agent sends what the first, second, fourth and fifth criteria of M1 need.
- **D-253** (part) An agent is a plugin of one capability with a contract of its own.
- **D-283** (part) An agent can withdraw an intent.
- **D-307** (part) The core knows its caller as one install of the plugin.
- **D-298** (part) An agent writes a review in its wake, which its next wake starts from.
- **D-300** (part) The contract doesn't say which broker is behind it.

## Verification

| Behavior | Tests | Requirement |
|---|---|---|
| An agent's manifest that asks for a host, an in-cluster service, a Secret, another capability or tier T0 is refused; an agent's workload, NetworkPolicy and pod reach the core's plugin port alone, whatever the grant approves | [agent_test.go](../../internal/plugins/agent_test.go), [agent_compile_test.go](../../internal/plugins/agent_compile_test.go), [operator/agent_test.go](../../internal/plugins/operator/agent_test.go) | REQ-plugins-agent-reaches-core-only |
| The install and an upgrade say what an agent is told and may do | [cli/agent_test.go](../../internal/plugins/cli/agent_test.go): `TestRenderAgent` | REQ-plugins-cli-agent-shown |
| `ServeAgent`'s server takes calls from the core alone, starts nothing it couldn't read, runs one wake at a time and ends it on a stop, a broken stream or its time; a wake that goes on after a stop, its time or a broken stream ends the process; no text of the agent's leaves it | [agent_test.go](../../sdk/go/openfief/agent_test.go), [agent_exit_test.go](../../sdk/go/openfief/agent_exit_test.go), [agent_timeout_test.go](../../sdk/go/openfief/agent_timeout_test.go) | REQ-sdk-go-serve-agent |
| `agenttest.Core` refuses what the contract doesn't allow | [agenttest_test.go](../../sdk/go/openfief/agenttest/agenttest_test.go) | REQ-sdk-go-agenttest |
| Each script sends what it should for its fief, the contract allows all of it, and `trade` sends the same in every wake of a day | [script_test.go](../../plugins/agent-scripted/script/script_test.go), [agent_test.go](../../plugins/agent-scripted/agent_test.go) | REQ-plugins-agent-scripted-scripts |
| Each intent of `refusals` is denied by its own rule and no other | [scriptedagent_test.go](../../cmd/core/scriptedagent_test.go) | REQ-plugins-agent-scripted-scripts |
| The scripted agent repeats an intent under its ID when the answer got lost, and ends the wake once nothing more will be taken | [agent_test.go](../../plugins/agent-scripted/agent_test.go) | REQ-plugins-agent-scripted-sends |
| The scripted agent ends each wake with a review of that wake's facts within the contract's limits, and one that can't be written fails nothing | [agent_test.go](../../plugins/agent-scripted/agent_test.go), [script_test.go](../../plugins/agent-scripted/script/script_test.go): `TestAReviewOfAFullFief` | REQ-plugins-agent-scripted-review |
| Its manifest asks for the agent capability alone, and its config names one of the scripts | [config_test.go](../../plugins/agent-scripted/config_test.go) | REQ-plugins-agent-scripted-config |
| The core lets in the token of an installed plugin that may use `agent`, and of no earlier install | [agentcallers_test.go](../../cmd/core/agentcallers_test.go): `TestWhichAgentCalls`, `TestAgentsBehindTheWatch` | REQ-core-agent-caller-install |
| A call is for the caller's own wake, fief, instruments and intents, and everything else reads alike; the fief's own agent is told why it may not call now | [agenttools_test.go](../../cmd/core/agenttools_test.go), [tools_test.go](../../internal/orchestration/app/agenttools/tools_test.go) | REQ-orchestration-agent-tools-own |
| A review has its parts within their limits, and one over a limit is refused with a text that names the part | [review_test.go](../../internal/orchestration/review_test.go) | REQ-orchestration-review-shape |
| A review may propose a thesis in a thesis's parts and limits; it is stored and handed back with it, and the thesis stays as it was | [review_test.go](../../internal/orchestration/review_test.go), [wakes_review_test.go](../../cmd/core/wakes_review_test.go), [agentreviews_test.go](../../cmd/core/agentreviews_test.go): `TestAnAgentProposesAThesis` | REQ-orchestration-thesis-proposal |
| A review is kept, one per wake, and never changed or deleted | [wakes_review_test.go](../../cmd/core/wakes_review_test.go) | REQ-orchestration-review-kept |
| The fief's agent writes a review in its open wake alone, the next wake is handed it, and the audit log names it without a word of it | [agentreviews_test.go](../../cmd/core/agentreviews_test.go), [tools_test.go](../../internal/orchestration/app/agenttools/tools_test.go): `TestWriteReview` | REQ-orchestration-review-written |
| An intent keeps the wake it was first sent in, so an order's reason is that wake's review | [agentreviews_test.go](../../cmd/core/agentreviews_test.go): `TestAnOrdersReasonIsOneStepAway` | REQ-execution-intent-wake |
| An agent's calls are capped | [tools_test.go](../../internal/orchestration/app/agenttools/tools_test.go): `TestCallsAreCapped` | REQ-orchestration-agent-tools-capped |
| What an agent is told of its intents, what it withdraws, and that no log line has what it wrote | [agenttools_test.go](../../cmd/core/agenttools_test.go), [convert_internal_test.go](../../internal/orchestration/connectapi/convert_internal_test.go) | REQ-orchestration-agent-tools-intents |

## Not built yet

- Why an intent ended, other than by a rule: nothing stores it.
- An agent's model. An agent that thinks needs the core to pass its calls to a [model provider](models.md) (D-254), which has no part of the contract yet.
- The owner's pages of the reviews (D-297, D-298). The core serves them ([Fiefs](fiefs.md#wakes-and-reviews)), and no page shows them yet.
- A page on which the owner reads and accepts the [thesis text an agent proposes](thesis.md#what-an-agent-proposes) (D-301): the core takes and serves it. The scripted agent proposes none, and a proposal made in a conversation (D-299) waits for the conversations.
- Conversations, notes, wake settings and requests for one-off wakes (D-305).
- The agent eval, which any other agent has to pass before it trades (D-256): nothing records a passed one, so until then only the scripted agent trades.

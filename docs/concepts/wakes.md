---
title: Wakes
description: When a fief's agent wakes. Its schedule, the events that wake it and their daily cap, what keeps it asleep, and how a wake is recorded, run and ended so that no agent is woken twice and no fief gets stuck.
covers:
  - internal/orchestration/**
  - cmd/core/fiefwakes.go
  - internal/orchestration/app/telling.go
  - cmd/core/agentwakes.go
  - cmd/core/wakeaudit.go
  - cmd/core/pricemoves.go
  - cmd/core/fiefchanges.go
  - internal/views/connectapi/fiefwakesettings.go
---

An [agent](../glossary.md) doesn't run all the time. It is woken, works through what it is told, and stops. A [wake](../glossary.md) is one such run, for one [fief](fiefs.md), and the `orchestration` context decides when there is one (D-260).

**The core wakes agents with trading on.** With [`--trading=simulated`](fiefs.md#the-cores-trading) it runs all of this ([agentwakes.go](../../cmd/core/agentwakes.go)), and in a Kubernetes cluster it calls the agents' plugins ([How an agent is reached](#how-an-agent-is-reached)). Outside one there is no agent: `startsNobody` fails each time, so a wake ends as `not_started`, is tried again like any other, and after three the owner has one [item](attention.md#agent-trading) that says so. With trading off nothing here runs. [Not built yet](#not-built-yet) lists what is missing.

## Concepts

**The schedule.** Every fief has a [wake schedule](../glossary.md), and each scheduled wake is due at the close of a trading day. A long-term thesis wakes its agent once a week and a short-term one after every trading day, until the owner sets something else. A weekly schedule has a weekday: by default the one on which the agent could first be woken. When the market is closed on that day, the wake is due at the next close. Wakes missed while the core was down become one. On an account that trades in several markets, a trading day closes with the last of them.

**The day's prices.** A scheduled wake that is due starts once that day's prices have arrived, so the agent doesn't decide on yesterday's. It waits four hours after the close at most: a source that is down makes a wake late and never cancels it. After that the agent wakes without the prices and is told so (`Wake.NoPrices`). Events wake it as ever meanwhile.

**Events.** A fill, a decided approval, a denied intent, a price move (below), a price the agent registered and a note of the reader's wake the agent, and so does its fief when it becomes active (`orchestration.EventActivated`), for the first time or again after a kill or a suspension. A lease breach and a kill don't, since both suspend the fief: the agent learns of them at its next wake. An event is known by its fief, its kind and the ID of what happened, so one delivered again is no new one. It carries that ID and nothing else, never an amount or a text (GR-12). The ID is plain ASCII of at most 256 bytes; `orchestration.RefOf` gives one from outside, such as a broker's, a reference that always is.

**Price moves.** The owner may set a percentage on a fief (D-304). An instrument on the fief's list (the ones its rules name) that closes further than that from its previous close, up or down, wakes the agent (`orchestration.PriceMove`). A move of exactly the percentage doesn't.

- Nothing is set until the owner sets it: a form is to suggest 5 percent (`orchestration.SuggestedPriceMovePercent`). It is a decimal above 0 and below 100.
- The previous close is the last one stored before the newest, and only a newest close of the venue's last completed trading day counts. So an old pair of closes wakes nobody, after a restart or an import of history.
- Setting or changing the percentage passes over the newest close stored of each instrument then.
- Nothing can be told, and nobody is woken, with a close missing or of zero, two currencies, or either close disputed by another source and not acknowledged (D-112). A fief whose market has no calendar has no price moves.
- The look at an active fief takes each move in as an event, `price_trigger`, known by the ISIN and the day: the same close seen again, or corrected later that day, is the same event. Moves of several instruments found together wake the agent once.
- The agent is told that a price moved (`WAKE_EVENT_KIND_PRICE_MOVED`), not which: it reads the closes.

**The owner's settings.** Per fief, the owner sets the schedule, the cap and the price move with `SetFiefWakeSettings`, and reads them beside the defaults with `GetFiefWakeSettings` ([Fiefs](fiefs.md#what-the-owner-changes)). A wake gives the agent nothing more, so their session is enough and no passkey is asked (D-304). A part that is left out stays, a price move is taken away by setting `none`, and all that is sent is stored or none of it (`Wakes.SetSettings`). A demo's visitor, a viewer, a script token and an agent are refused, and read none of it.

**The cap.** Events may cause three wakes a day, by the owner's calendar, unless the owner sets another number. Scheduled wakes and the wake of a fief that became active are outside it. Only a wake its agent heard of counts, and the days go by the database's clock, which is one for all replicas (only a demo's past, which is played, has a clock of its own: `WithClock`). One wake takes the events there are, up to 50, so ten fills that arrive together count once. In a flood the oldest go first, and the rest is held for the next wake.

**What keeps an agent asleep.** No agent is woken while agents are switched off (D-212), the core doesn't enforce agents' permissions with SpiceDB (D-261), a kill stands over it (D-275) or its fief isn't active (D-239). Nor is one that isn't the install its fief is leased to (`BlockAgentLost`), or that SpiceDB doesn't let act on the fief (`BlockNotGranted`): a fief can be active a moment before SpiceDB has it. Each of these is known of one fief (`followedFiefs` in [fiefwakes.go](../../cmd/core/fiefwakes.go)), and says nothing of another. While any of these can't be read, no agent is woken either. What happens meanwhile is held for the next wake and causes none, so clearing a kill starts no agent. That a fief became active is the exception while agents are switched off, their permissions aren't enforced or SpiceDB hasn't the fief yet: its agent wakes for it once that is over.

**What stops an agent that runs.** A kill over it does, and only over it: another agent's wake goes on. So does switching agents off, and a core that no longer enforces permissions with SpiceDB, since nothing may call a model then. The next look sees it, within a minute, or at once when the kill's event comes with it, and the wake ends as failed with that as the reason. A kill the owner has cleared by then still ends the wake it met. A switch that can't be read stops nobody. A kill the owner cleared before the agent started, the fief approved again, stops nothing either.

An agent whose fief is revoked or closed is stopped too, and its calls are refused: the lease it worked under is gone. So is one whose plugin was installed again or uninstalled while it ran, and one that SpiceDB doesn't let act on its fief any more.

A suspension stops nobody either, but refuses each call from then on, a read too: an agent acts on an active fief alone (D-239). It is told of the breach at its next wake, and its wake ends when it gives up or its time is up.

**Calls are refused first.** Stopping an agent takes a moment and may fail. So every call it makes, to a model, to a tool or with an intent, goes through `Wakes.Call`, which refuses it from the moment the kill stands, the switch is off or the fief isn't active any more, once the wake's time is up, and while it is being stopped. It asks before the call and again after, so one that was on its way when the kill came brings the agent nothing. A kill that was raised and cleared between two calls refuses the next one as well, by its event: whoever raises a kill sends an `EventKill` to every fief it reaches (`app.Kills`). It is sent once the kill stands, in a transaction of its own, since a kill succeeds whatever happens to its events. From the moment the kill is recorded the gateway refuses the agent's intents, and an agent that started in between is stopped when the event arrives. The gateway checks an intent against the kills once more in its own transaction. While the switches or the kills can't be read, a call fails.

**A time limit.** An agent works 30 minutes in one wake at most, and is stopped then.

**A wake nobody heard of.** The runner says when an agent is awake, and that is stored. A wake that ends before it, since no agent could be started, the core was replaced or crashed, or a switch couldn't be read any more, is tried again with its events: after 5 minutes, then after 15, three tries at most, and within 24 hours of the close or the event it was for. What happens in the pause waits for the next try. The wake of a new close takes its place. A kill, a fief that isn't active or agents switched off in the pause end the tries, so clearing a kill starts no agent. After three wakes in a row that reached nobody `Wakes.Unreached` names the fief, with when that began, and `Wakes.Unwoken` with it.

**An agent that keeps failing.** A wake the agent heard of isn't tried again. After three failures in a row `Wakes.Failing` names the fief, with when they began, and the owner is told once. A wake that is done ends them. One that was stopped or cut short by the core doesn't count.

A failure counts, against the agent and the events it was told, only once the runner said that the agent was awake. A wake no agent started for ends as `not_started`, and one whose core crashed as `core_lost`: neither says anything of the agent, and both are tried again unless the agent was awake.

## How it works

`orchestration.Decide` is a pure function from the situation of one fief to what happens:

| Situation | Scheduled wake that is due | Events |
|---|---|---|
| The agent may be woken | Starts, and takes the events | Start one wake, within the cap |
| Over the cap | Starts, and takes the events | Held; a fief that became active still wakes its agent |
| A wake is running | Starts once it ended | Wait, and cause one wake once it ended |
| The last wake reached nobody and is to be tried again | Starts, and takes its place | Wait, and go with the next try |
| Killed, the fief isn't active, or its agent isn't the one it is leased to | Skipped | Held, if they came before that was asked |
| Agents are off, permissions aren't enforced, or SpiceDB doesn't give the agent its fief | Skipped once it is as late as one waits for prices; until then it starts when that is over | Held, as above |
| It isn't known whether it can | Waits | Wait |

A held event goes with the next wake, whatever causes that one, and causes none itself. So nothing piles up behind a kill or a switch that is off and starts an agent the moment it is cleared.

```mermaid
stateDiagram-v2
  [*] --> recorded: Consider
  recorded --> running: Run, by one caller only
  recorded --> failed: the agent can't be woken any more
  running --> done: the agent ended it
  running --> failed: the agent failed or never started, was stopped for a block, or its core stopped or crashed
  running --> timed_out: its time was up
  done --> [*]
  failed --> [*]
  timed_out --> [*]
```

- `Wakes.Receive` stores an event in the transaction of what it tells of, so there is one exactly when the other is stored, and asks for the fief to be considered. An event that can't be told is refused with `ErrInvalidEvent` before the database is touched: the sender logs it and goes on with its own change.
- `Wakes.Tick` asks for a look at every fief each minute, which also makes up for anything lost. A fief has one look waiting at a time, however many events arrive. `Wakes.Consider`, the look, reads what decides, then holds the fief's row, decides and records the wake with its cause and its events. The job that runs it is inserted in the same transaction.
- `Wakes.Run` asks again whether the agent may be woken, since a kill may have begun meanwhile, moves the wake to running, asks once more, and calls the runner. The last question is for a core that was paused in between. It starts no wake that is overdue. A wake refused before it ran doesn't count against the cap.
- `Wakes.Stop` has the runner stop a wake and ends it. It is a job of its own, so an agent that can't be stopped keeps no other fief waiting, and each look asks for it again until it worked. How the wake ends is stored with the first time it is asked for, and it ends so even if the agent ends it first.
- The events of a wake that didn't end as done are held for the next one, so an agent may be told of an event twice. An event that three wakes failed or timed out with is set aside: it stays stored, and no wake takes it any more, since it may be what breaks the agent.
- A new schedule wakes nobody for a time that has passed. A wake that was due under the last one and still waits is kept, so the change fails with `ErrNoCalendar` while the trading calendar can't be read.

**What was planned.** Each look stores when the fief's next scheduled wake is due. That time stands until an agent was reached or the wake was skipped for something known, a kill or a switch that is off, so a wake that nothing deals with shows, whatever the reason is: no worker, a switch or a calendar that can't be read, or no agent that starts in any of its tries. `Wakes.Unwoken` names the fief once that is longer ago than a wake may take, or once three wakes in a row, planned or not, reached nobody. That is one thing for the owner to know, however it shows. A fief whose agent isn't the one it is leased to is left out, since the owner is told of that apart (`fief-agent-lost`). A new schedule doesn't end it, since no agent was reached by that. Once three wakes failed it says since when, and that stays the same from one planned wake to the next: the owner is told once and not with every schedule. A planned time that the calendar has no close at any more, as after a holiday was added, is dropped.

**Several replicas and crashes.** Every decision on a fief is made holding its row, and a unique index allows one open wake per fief. Only the caller that moves a wake from recorded to running runs it. Each open wake has a time by which it should have gone on. After it, any replica asks again for a wake that never started. One that was running is taken for crashed: the runner first makes sure that nothing of it runs any more (`Runner.Stop`), and only then is it ended and the fief free. While that fails, the fief gets no second wake.

**What an agent calls its wake.** A wake's ID is one count for the whole install, so its number would tell an agent how often the others wake. Each wake therefore also has a random name (`app.WakeName`), and that is what an agent gets and gives back. `Wakes.Named` finds it only among the agent's own: another agent's wake gets the same answer as a name that nobody has.

**What the runner promises.** All of this rests on the port's contract, which `app.Runner` spells out and `runnertest` can break point by point: a stopped wake never starts, `Stop` stops the wake it is given and no other of the fief, `Run` returns when its context ends, and the core's grace period is longer than the time to stop an agent and store the end.

**The market.** `fiefMarkets` ([fiefwakes.go](../../cmd/core/fiefwakes.go)) answers both questions about a fief's market from what the fief holds and what its rules let it trade. The only trading calendar is the [simulated venue's](fiefs.md#how-it-works), whose days end at midnight in the install's time zone, so that is when its wakes are due. A fief with one instrument from elsewhere has no calendar: no schedule wakes its agent, and only events do. A day's prices have arrived once a close of that day is stored of every one of the instruments.

**The fiefs.** `followedFiefs` in the same file tells which fiefs are active or suspended, and each one's agent, state and horizon, and since when it is active. The horizon is that of the thesis's latest version, so an edit that changes it changes the default schedule. An active fief whose thesis can't be read wakes nobody. Where another try wouldn't help, since the rows make no fief or thesis or the thesis is gone, the error says so (`app.ErrUnreadable`), and only then is the owner told.

**What agents are told of.** `Telling` ([telling.go](../../internal/orchestration/app/telling.go)) makes an event of what the fiefs and the order gateway publish, in the transaction that publishes it: a fief that became active, by the ID of the approval that did it, a fill, by the ID of its intent and a hash of the broker's ID for the fill (`orchestration.FillRef`), so that the agent learns which of its intents it was and never the broker's name, an intent a rule denied, the owner's answer to an intent, as the ledger says on the event, a suspension for a breach or at the drawdown limit, and a kill, for every fief it reaches. The owner answers an intent by approving it, also when the rules then refuse it, by denying it, on the approval page or elsewhere, and by saying that they placed its order. Nothing else is an answer: a request that expired, a lower mode, a revocation, a kill, a cancel, the settling of an order that nobody reported, and the owner's own sale tell the agent nothing of the kind.

**River.** `internal/orchestration/jobs` has the five jobs: the tick every minute, the look at one fief, which first takes in its price moves, the run of one wake on a queue of its own, whose workers are how many agents are awake at once, the stop of one wake on another, and the forgetting once a day. None is tried again by River, since the next look does that. The core looks at one fief at a time, and has two agents awake at once at most. Each step holds one connection to the database at most and none while an agent runs, so no number of wakes can use up the pool and wait for itself. While a demo's history is played none of them does anything ([Demo](../dev/demo.md#the-core-while-the-history-is-played)): to the core's clock every wake of it is long overdue.

**A shutdown.** A wake may last longer than the core has to stop. So it ends as `core_stopped` as soon as the core begins to stop, and is tried again by the next core unless its agent was awake.

**Changes.** Each state of a wake and each setting of the owner's is written to the audit log in the transaction that stores it (D-211), and a change whose entry can't be written isn't made ([wakeaudit.go](../../cmd/core/wakeaudit.go)). A wake's entry, `wake_changed`, says why it was recorded or what it failed for, and a setting is a `fief_changed` in the owner's name. Each setting has its own entry, and one that is set already changes nothing and writes none.

**What is forgotten.** `Wakes.Forget` deletes an event 90 days after the last wake that took it ended, and a wake after a year. A review stays, and of a wake that ended without one nothing stays here. The audit log keeps the states of each. An event the agent hasn't been told of stays, and so does one that was set aside, until the owner has seen it. An event delivered again after it was forgotten counts as new.

**Reviews are kept.** An agent's [review](../glossary.md) of its fief is stored with the wake it was written in (D-298), one per wake at most. The database refuses to change or delete one, and forgetting a wake leaves its review, which for that reason keeps the wake's cause, when it began and the kinds of the events it told the agent of, as the core had them. A wake that ended without one is told from the others by that (`app.Wake.Reviewed`). The review keeps the wake's name too, by which the owner's reads name a wake: its number is one sequence for the install and is shown to nobody. A review holds the agent's text, which no log has (GR-12) and which has no character that hides or turns it ([review.go](../../internal/orchestration/review.go)). Its entry in the [audit log](identity.md#audit-log) names the fief, the wake and the thesis version, in the transaction that stores it ([wakeaudit.go](../../cmd/core/wakeaudit.go)). The agent writes it with [`WriteReview`](agents.md#the-review).

**A review's records** ([records.go](../../internal/orchestration/app/records.go)) are the core's figures of the fief as the review was written (D-320), stored with it in its transaction and guarded against change as it is. They are read through the `Figures` port, apart in that transaction, so that a read that fails leaves the review stored with the figures not known ([Agents](agents.md#the-review)).

**The owner's list of wakes** ([listed.go](../../internal/orchestration/postgres/listed.go)) is a fief's wakes newest first, a page at a time, each with when it began, why, what it told the agent of, how it stands and whether it has a review. A wake that is forgotten is still in it when it left a review, whichever install of the agent wrote it, with what the review keeps of it; how it ended is gone. The event kinds of a wake without a review are gone once its events are forgotten.

## Known limits

A split reads as a price move: the closes are as the source delivered them, so a split of two for one wakes the agent as a fall of a half would.

## Settings

These are settings of the install, `orchestration.Limits`. `Limits.Check` refuses values that make no sense before anything starts. **They can't be set yet**: they have no environment variables, and the core takes the defaults of `orchestration.DefaultLimits`.

| Setting | Default | What it is | Allowed |
|---|---|---|---|
| `Prices` | 4 hours | How long after the close a scheduled wake waits for the day's prices at most | Above zero, 12 hours at most, so the wait is over before the next close |
| `KeepEvents` | 90 days | How long an event is kept once the last wake that took it ended | Above zero |
| `KeepWakes` | 365 days | How long a wake is kept once it ended | At least as long as `KeepEvents` |
| `Failures` | 3 | After how many failed wakes in a row the owner is told | 1 or more |
| `Run` | 30 minutes | How long an agent may work in one wake | Above zero |
| `Start` | 10 minutes | How long a recorded wake waits to be started before it is asked for again | Above zero |
| `Stop` | 1 minute | How long stopping an agent may take before it is asked for again. A wake that still runs after `Run`, `Stop` and one more minute is taken for crashed | Above zero |

## Decisions

D-260 (schedule, events, cap), D-212 (the Agents toggle), D-275 (kills), D-261 (permissions) and D-239 (a fief's states) in [DESIGN.md](../DESIGN.md).

Some of this is how the design reads D-260 and D-212, and not the author's words: a scheduled wake waits for the day's prices, up to a limit; a kill, the switch, a fief that is revoked or closed and one that isn't the agent's any more stop a running agent and refuse its calls, while a suspension only refuses them; a scheduled wake that agents were switched off for still starts within the time one waits for prices; a wake lasts 30 minutes; the weekday of a weekly wake; wakes skipped while an agent can't be woken aren't made up for; an event over the cap goes with the next wake; the last close of several markets counts; a wake its agent heard of isn't repeated, and one nobody heard of is, three times within a day; only wakes an agent heard of count against the cap; and a fief that becomes active while agents are switched off, or while their permissions aren't enforced, wakes its agent once that is over, though not after a kill or a suspension that came first.

## Verification

- The rules are table tests: [schedule_test.go](../../internal/orchestration/schedule_test.go) and [decide_test.go](../../internal/orchestration/decide_test.go).
- [pricemove_test.go](../../internal/orchestration/pricemove_test.go) has the rule of a price move, and [wakes_pricemove_test.go](../../cmd/core/wakes_pricemove_test.go) has moves wake an agent, a changed percentage, the owner setting it, and the list and closes as they are read.
- [wakesettings_test.go](../../cmd/core/wakesettings_test.go) has the owner read and set the three settings, and a refused change leave all of them as they were.
- [wakes_test.go](../../cmd/core/wakes_test.go) runs the whole flow over PostgreSQL and the job queue, with real fiefs and kills and a scripted runner: repeated events, several replicas at once, a crash mid-wake, a lost job, and a kill between a wake's record and its start.
- [wakes_kill_test.go](../../cmd/core/wakes_kill_test.go) has a kill come just as an agent is started, while the core restarts, and during a call; [wakes_prices_test.go](../../cmd/core/wakes_prices_test.go) has prices come late or never, and an agent fail wake after wake.
- [wakes_blame_test.go](../../cmd/core/wakes_blame_test.go) covers what a failed wake is held against, a kill that was cleared before anybody looked, and a fief that is over.
- [wakes_activation_test.go](../../cmd/core/wakes_activation_test.go) has a fief become active, for the first time and again after a kill, over the cap, and with a kill that comes first.
- [wakes_repeat_test.go](../../cmd/core/wakes_repeat_test.go) has a wake reach nobody: its next tries, what ends them, what the cap counts, a stop that takes all its time, and a wake that starts between a kill and its event.
- [agentwakes_test.go](../../cmd/core/agentwakes_test.go) runs the wakes over the parts the core makes, with River and with one connection to the database, and has the core stop while an agent is awake.
- [fiefwakes_test.go](../../cmd/core/fiefwakes_test.go) has the simulated market's closes around a weekend and a change of the clocks, a day's prices arriving one by one, and fiefs with an instrument from elsewhere.
- [wakes_forget_test.go](../../cmd/core/wakes_forget_test.go) has events and wakes grow old, one of them still open, set aside or waiting.
- [wakes_stop_test.go](../../cmd/core/wakes_stop_test.go) covers what goes wrong beside that: agents switched off while one runs, a paused core, a stop that fails, a flood of events, an event that breaks the agent, a schedule changed while a wake waits, and each promise of the runner's, kept and broken.

## How an agent is reached

What starts an agent is a port, `app.Runner`. The one behind it in a cluster ([connectrpc](../../internal/orchestration/connectrpc/runner.go), made in [agentrunner.go](../../cmd/core/agentrunner.go)) speaks the [agent contract](agents.md): it calls the plugin's `AgentService` at its Service, with a token that only that plugin takes for the core's (D-59).

```mermaid
sequenceDiagram
  participant C as Core
  participant A as Agent plugin
  C->>A: Wake(wake's name)
  A->>C: GetWake: why, and what happened
  A-->>C: I'm awake
  Note over A,C: The agent works and calls the core
  A-->>C: The stream ends: done, or failed
  C->>A: Stop(wake's name), when the wake failed or is to be stopped
```

- **It tells the agent the wake's name alone.** The agent reads the rest from the core. So a call that arrives late starts nothing: the wake is over by then, and the core refuses to let it be read.
- **It takes an agent that isn't awake after a minute as not started.** The plugin may be missing, still starting or busy with another wake.
- **It asks for a stop each second until the agent confirms it, 15 seconds at most** (`Limits.Stop`). An agent that doesn't stop in time ends its own process and is there again within seconds. One whose plugin is uninstalled has nothing left to stop. What stays unconfirmed is asked for again at each look, and its calls are refused all the while.
- **A core that stops has the time to stop its agents.** With trading on it doesn't start with a `--shutdown-timeout` under 20 seconds: 15 to stop an agent and 5 to store how its wake ended.
- **It repeats nothing an agent says.** The reason of a failure that the core keeps and logs is the code alone (GR-12).

## Not built yet

- The agents' model access and spend.
- An owner's action that brings an event back that was set aside. It is built with the page that shows such events.
- The agent's own price triggers, which nothing sends.
- The kinds of news (D-304). There is no reader and no news source yet, so there is no setting for them and nothing sends the reader's notes.
- A trading calendar of a real exchange.
- The pages where the owner sees and sets the schedule, the cap and the price move.
- The page of a fief's wakes and [reviews](agents.md#the-review) (D-298). The core serves them ([Fiefs](fiefs.md#wakes-and-reviews)).

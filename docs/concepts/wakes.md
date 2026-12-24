---
title: Wakes
description: When a fief's agent wakes. Its schedule, the events that wake it and their daily cap, what keeps it asleep, and how a wake is recorded, run and ended so that no agent is woken twice and no fief gets stuck.
covers:
  - internal/orchestration/**
---

An [agent](../glossary.md) doesn't run all the time. It is woken, works through what it is told, and stops. A [wake](../glossary.md) is one such run, for one [fief](fiefs.md), and the `orchestration` context decides when there is one (D-260).

**Nothing in the product calls this code yet.** No agent runs: what would start one is a port, `app.Runner`, and only a scripted one in the tests stands behind it. [Not built yet](#not-built-yet) lists what is missing.

## Concepts

**The schedule.** Every fief has a [wake schedule](../glossary.md), and each scheduled wake is due at the close of a trading day. A long-term thesis wakes its agent once a week and a short-term one after every trading day, until the owner sets something else. A weekly schedule has a weekday: by default the one on which the agent could first be woken. When the market is closed on that day, the wake is due at the next close. Wakes missed while the core was down become one.

**Events.** A fill, a decided approval, a denied intent, a price the agent registered, a note of the reader's and the owner's feedback wake the agent. A lease breach and a kill don't, since both suspend the fief: the agent learns of them at its next wake. An event is known by its fief, its kind and the ID of what happened, so one delivered again is no new one. It carries that ID and nothing else, never an amount or a text (GR-12).

**The cap.** Events may cause three wakes a day, by the owner's calendar, unless the owner sets another number. Scheduled wakes and the owner's feedback are outside it. One wake takes every event there is, so ten fills that arrive together count once.

**What keeps an agent asleep.** No agent is woken while agents are switched off (D-212), the core doesn't enforce agents' permissions with SpiceDB (D-261), a kill stands over it (D-275) or its fief isn't active (D-239). While any of these can't be read, no agent is woken either.

## How it works

`orchestration.Decide` is a pure function from the situation of one fief to what happens:

| Situation | Scheduled wake that is due | Events |
|---|---|---|
| The agent may be woken | Starts, and takes every event | Start one wake, within the cap |
| Over the cap | Starts, and takes every event | Held; the owner's feedback still wakes |
| A wake is running | Starts once it ended | Wait, and cause one wake once it ended |
| The agent can't be woken | Skipped | Held |
| It isn't known whether it can | Waits | Wait |

A held event goes with the next wake, whatever causes that one, and causes none itself. So nothing piles up behind a kill or a switch that is off and starts an agent the moment it is cleared.

```mermaid
stateDiagram-v2
  [*] --> recorded: Consider
  recorded --> running: Run, by one caller only
  recorded --> failed: the agent can't be woken any more
  running --> done: the agent ended it
  running --> failed: the agent failed, or the core stopped
  running --> timed_out: its time was up, or its core crashed
  done --> [*]
  failed --> [*]
  timed_out --> [*]
```

- `Wakes.Receive` stores an event in the transaction of what it tells of, so there is one exactly when the other is stored, and asks for the fief to be considered.
- `Wakes.Tick` considers every fief each minute, which also makes up for anything lost. `Wakes.Consider` reads what decides, then holds the fief's row, decides and records the wake with its cause and its events. The job that runs it is inserted in the same transaction.
- `Wakes.Run` asks again whether the agent may be woken, since a kill may have begun meanwhile, moves the wake to running and calls the runner. A wake refused there doesn't count against the cap.
- The events of a wake that didn't end as done are held for the next one, so an agent may be told of an event twice, and is never left without it. A failed wake isn't tried again.

**Several replicas and crashes.** Every decision on a fief is made holding its row, and a unique index allows one open wake per fief. Only the caller that moves a wake from recorded to running runs it. Each open wake has a time by which it should have gone on. After it, any replica asks again for a wake that never started. One that was running is taken for crashed: the runner first makes sure that nothing of it runs any more (`Runner.Stop`), and only then is it ended and the fief free. While that fails, the fief gets no second wake.

**River.** `internal/orchestration/jobs` has the three jobs: the look every minute, the look at one fief, and the run of one wake on a queue of its own, whose workers are how many agents are awake at once. None is tried again by River, since the next look does that.

**Changes.** Each state of a wake and each setting of the owner's is written to the audit log in the transaction that stores it (D-211), and a change whose entry can't be written isn't made. The owner sets the schedule and the cap in their own session.

## Decisions

D-260 (schedule, events, cap), D-212 (the Agents toggle), D-275 (kills), D-261 (permissions) and D-239 (a fief's states) in [DESIGN.md](../DESIGN.md).

Where they leave a point open, the code takes what lets less happen, for the author to confirm: scheduled wakes skipped while an agent can't be woken are not made up for, an event over the cap wakes nobody the next day either, a failed wake isn't repeated, and a fief that becomes active waits for its first close.

## Verification

- The rules are table tests: [schedule_test.go](../../internal/orchestration/schedule_test.go) and [decide_test.go](../../internal/orchestration/decide_test.go).
- [wakes_test.go](../../cmd/core/wakes_test.go) runs the whole flow over PostgreSQL and the job queue, with real fiefs and kills and a scripted runner: repeated events, several replicas at once, a crash mid-wake, a lost job, and a kill between a wake's record and its start.

## Not built yet

- What really wakes an agent: the pods, the API an agent calls, and its model access and spend.
- The sources of the events. The gateway, the approvals and the rules don't send any yet, and there are no price triggers, reader or feedback.
- A trading calendar, which nothing in the core has yet.
- The wiring into the core, and the pages where the owner sees and sets a schedule.

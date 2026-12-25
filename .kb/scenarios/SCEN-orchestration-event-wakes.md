---
title: Given a cap of three event wakes, when four events come one after another, then three wake the agent and the fourth goes with the next wake
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: SCEN-orchestration-event-wakes
type: scenario
---
Given three events that each woke the agent today, when a fourth arrives, then nobody is woken, today or because the next day begins; a fief that becomes active then wakes the agent and the fourth event goes with it. Given an event delivered nine times, when all are taken in, then the agent wakes once. Given two fills during a wake, when it ends, then one more wake takes both. Given a change that isn't stored, then its event isn't either. Given 110 denied intents at once, when they are taken in, then one look is asked for and one wake takes 50 of them, and the rest goes with the next wakes. Given an event the agent fails with each time, when three wakes failed, then the next wake goes without it.
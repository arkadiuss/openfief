---
title: Given a cap of three event wakes, when four events come one after another, then three wake the agent and the fourth goes with the next wake
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:53.587Z'
id: SCEN-orchestration-event-wakes
type: scenario
---
Given three events that each woke the agent today, when a fourth arrives, then nobody is woken, today or because the next day begins; the owner's feedback then wakes the agent and the fourth event goes with it. Given an event delivered nine times, when all are taken in, then the agent wakes once. Given two fills during a wake, when it ends, then one more wake takes both. Given a change that isn't stored, then its event isn't either. Given 110 denied intents and a word of the owner's at once, when they are taken in, then one look is asked for and one wake takes 50 of them with the owner's word, and the rest goes with the next wakes. Given an event the agent fails with each time, when three wakes failed, then the next wake goes without it.
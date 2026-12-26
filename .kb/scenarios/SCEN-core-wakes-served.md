---
title: Given a core that trades, when a fief becomes active, then its agent's wake is recorded, tried and entered in the audit log
status: active
origin:
  kind: agent
  ref: Author decisions D-211 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T19:28:30.000Z'
id: SCEN-core-wakes-served
type: scenario
---
Given a core that trades and can't start an agent, when a fief becomes active, then a wake is recorded for it, ends as not started and has an audit entry for each state. Given one connection is left in the core's pool, then the wake still goes through. Given an agent is awake, when the core begins to stop, then the wake ends as cut short at once.
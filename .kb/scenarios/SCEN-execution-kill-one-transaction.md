---
title: Given approved and active fiefs of two agents in two sleeves, when a kill of each scope begins, then every approval in the scope is voided at once and none outside it
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T22:05:17.946Z'
id: SCEN-execution-kill-one-transaction
type: scenario
---
Given two agents that each lease from two sleeves, each lease with an approved fief and an active one whose intent waits for the owner, when everything, a sleeve or an agent is killed, then in the scope the approved fiefs are proposed again, the active ones suspended and the intents released with their reservations, and outside it nothing changes. Given a kill about to do its last step, when the database is read from outside, then nothing of it shows, and when it is cut off there nothing of it is stored and its orders are named all the same. Given an approved fief whose rows can't be read, when its scope is killed, then the others are stopped, the error names it, the kill can't be cleared, and it is voided by a second kill once it is repaired. Given a kill of each scope at the same moment, then none fails and each approval is voided once.

Amounts and instruments are synthetic.
---
title: Given a fief that holds 10 units, when the account has 6, then the fief is suspended once that has stayed
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:49.615Z'
id: SCEN-execution-reconciled-with-broker
type: scenario
---
Given a fief that holds 10 units in an account, when 4 of them are sold directly and nobody reports it, then two comparisons over the time set find them missing, the fief is suspended for a reconciliation mismatch, its orders are cancelled, and one event names the record with both numbers; when a fill is late, or when the units are missing for one comparison only, then no fief is suspended.
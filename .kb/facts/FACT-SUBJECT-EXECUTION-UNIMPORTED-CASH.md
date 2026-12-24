---
title: Cash of an account that its ledger lacks
status: active
fact_kind: subject
subject_key: execution.unimported-cash
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:58:16.724Z'
id: FACT-SUBJECT-EXECUTION-UNIMPORTED-CASH
type: fact
---
Cash the broker reports for an account and the ledger doesn't have, such as a deposit that no import brought yet. It isn't what a fill of the gateway's orders brought, and it isn't part of any fief's lease.
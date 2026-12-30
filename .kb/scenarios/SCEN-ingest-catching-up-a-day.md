---
title: An instance that never finishes isn't catching up after a day
status: active
origin:
  kind: agent
  ref: The review of 2026-12-29 of the change for the author's first real deployment; D-94, D-49 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-29T23:50:46.000Z'
id: SCEN-ingest-catching-up-a-day
type: scenario
---
Given an instance whose syncs have left more to deliver for 24 hours, when it is asked whether it catches up, then it doesn't, until a sync leaves nothing and a later one leaves more again.
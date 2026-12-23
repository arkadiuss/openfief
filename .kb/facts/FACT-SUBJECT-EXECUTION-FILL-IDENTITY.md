---
title: Execution Fill Identity
status: active
fact_kind: subject
subject_key: execution.fill_identity
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:45.841Z'
id: FACT-SUBJECT-EXECUTION-FILL-IDENTITY
type: fact
---
How a fill is told apart from every other under proposal P-25: by the broker's execution ID, so that the same fill reported again is recognized and books nothing more.
---
title: When a connector instance counts as catching up
status: active
fact_kind: subject
subject_key: ingest.catching_up_state
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the Inbox said that market data stopped arriving while the treasury-bonds instance was still catching up; D-94 and D-130 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:18:15.000Z'
id: FACT-SUBJ-ingest-catching-up-state
type: fact
---
Whether an instance is still delivering what its source already holds, from its stored sync state; not whether a sync follows at once.
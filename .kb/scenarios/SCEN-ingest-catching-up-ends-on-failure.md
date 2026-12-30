---
title: An instance that keeps failing isn't catching up
status: active
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the Inbox said that market data stopped arriving while the treasury-bonds instance was still catching up; D-94 and D-130 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:18:15.000Z'
id: SCEN-ingest-catching-up-ends-on-failure
type: scenario
---
Given an instance whose last sync left more to deliver, when three syncs in a row fail, or its next sync is over an hour overdue, then it no longer counts as catching up, so its gap items say that values stopped.
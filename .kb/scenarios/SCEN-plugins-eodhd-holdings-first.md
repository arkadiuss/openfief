---
title: A short quota leaves out what the owner doesn't hold
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:14:02.160Z'
id: SCEN-plugins-eodhd-holdings-first
type: scenario
---
Given a quota for four of seven instruments and indices, two of them held, two of a fief and the rest only watched,

When a sync runs,

Then the held ones have prices first, then the fief's, and the missing prices say that all of them are secondary, whoever waited since the last sync.
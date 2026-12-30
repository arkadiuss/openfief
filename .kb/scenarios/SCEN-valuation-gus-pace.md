---
title: A fresh install's CPI requests are paced
status: active
origin:
  kind: agent
  ref: 'The author''s answer of 2026-12-29 about the first real deployment: data that wasn''t ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:31:59.000Z'
id: SCEN-valuation-gus-pace
type: scenario
---
Given a client asked for twelve years of CPI in a row, then no six requests start within one second, and a request after a pause waits for nothing.
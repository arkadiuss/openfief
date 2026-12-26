---
title: Given a stored price, when a sync sends it again, then nothing is revalued
status: active
origin:
  kind: agent
  ref: 'Coordinator session''s review of 3a9c71b4: revaluations queued for prices that didn''t change, 2026-12-25'
  recorded_at: '2026-12-25T06:04:02.095Z'
id: SCEN-valuation-same-price-again
type: scenario
---
Given a price a sync stored, when the next sync sends it again with the next day's, then its holder is revalued from the next day only; a changed volume alone revalues nothing, and a changed close or currency revalues from its own day.

Instruments and prices are synthetic.
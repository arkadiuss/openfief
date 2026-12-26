---
title: Given an open item, when its check can't say now what holds, then the item stays open and nothing fails
status: active
origin:
  kind: agent
  ref: Author decision D-246 in section 4 of docs/DESIGN.md, with the coordinator session's review of the attention items, 2026-12-26
  recorded_at: '2026-12-26T07:29:45.000Z'
id: SCEN-attention-undecided-check
type: scenario
---
Given an item that a check raised, when the check can't say now what holds, then the item stays as it is and the sweep doesn't fail. Given a core that starts after a time in which none ran, when it hasn't tried to compare an account with its broker, then nothing new is said of the old comparison. Given a core without trading, then the drawdown limits of active fiefs that can't be checked, the days that weren't judged and the intents that nothing can end stay told of.
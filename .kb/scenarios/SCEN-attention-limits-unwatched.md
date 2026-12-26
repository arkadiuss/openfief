---
title: Given a fief whose instrument gets no price for a week, when the owner looks, then one item says that its limit isn't checked and one that days weren't judged
status: active
origin:
  kind: agent
  ref: Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26
  recorded_at: '2026-12-26T03:12:42.000Z'
id: SCEN-attention-limits-unwatched
type: scenario
---
Given a fief whose instrument gets no price for a week, then one item says that its limit isn't checked and one names the first day that wasn't judged, and neither changes from day to day. Given the prices are back, then both close. Given a check that fails, then the owner is told after 15 minutes. Given a core that has just started, then no item changes before it has checked each fief.
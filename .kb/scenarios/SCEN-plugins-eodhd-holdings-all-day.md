---
title: A short quota over a day of syncs
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:16.264Z'
id: SCEN-plugins-eodhd-holdings-all-day
type: scenario
---
Given five holdings, ten instruments fiefs may trade and a quota that isn't enough for all in every sync,

When the core syncs through several days, at any interval, also by hand in between,

Then every sync prices all five holdings, and the fiefs' instruments share what is left.
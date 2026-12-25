---
title: Given a quota for three of five instruments, when two syncs run, then each has a price
status: active
origin:
  kind: agent
  ref: Coordinator session's brief on EODHD's used-up quota, 2026-12-25
  recorded_at: '2026-12-25T04:25:58.100Z'
id: SCEN-plugins-eodhd-quota
type: scenario
---
Given five instruments and a quota for three of them, when a sync runs, then three have prices, the missing prices say that two have none and why, and the next sync, after the usual interval, starts with those two. Given instruments EODHD doesn't list, a small quota each day and new instruments bought meanwhile, when syncs run for a month, then no listed instrument waits for ever. Given a quota that is used up already, when a sync runs, then it completes with no prices, all of them missing.

Instruments and prices are synthetic.
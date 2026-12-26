---
title: A lost transaction comes back under another name
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:16.992Z'
id: SCEN-execution-hand-returned
type: scenario
---
Given two orders of ten units placed by hand and one transaction that filled the first
When the import loses it and brings one like it under another ID
Then the second order stays unfilled and the owner is asked
When they say it is the lost one
Then nothing more is booked.
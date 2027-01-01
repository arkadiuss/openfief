---
title: A fall just above the limit doesn't read as at it
status: active
origin:
  kind: agent
  ref: Coordinator session's check of the demo's fief pages, which showed a fall with seven decimal places, under author decision D-246 in docs/DESIGN.md, 2027-01-01
  recorded_at: '2027-01-01T01:00:10.000Z'
id: SCEN-ui-fief-fall-cut
type: scenario
---
Given an active fief with a drawdown limit of 20%, when it is 19.99999999% below its peak, then the list and its page say 19.99% and not 20%.
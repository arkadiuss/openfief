---
title: A fief sells the earlier of two buys of one day first
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-249, and the review of alpha.4 on the order of a fief's lots
  recorded_at: '2027-01-01T16:50:43.000Z'
id: SCEN-execution-fief-lots-by-fill-time
type: scenario
---
Given a fief that bought an instrument twice on one day, and the text of the later fill's execution ID comes before the earlier one's,
when it sells as many units as the earlier buy,
then the sale takes the earlier buy's cost and the later buy's lot is left.
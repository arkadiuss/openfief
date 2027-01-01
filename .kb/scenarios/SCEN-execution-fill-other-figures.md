---
title: A broker reports a booked fill again with another price
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-294, and the review of alpha.4 on a fill reported again with other figures
  recorded_at: '2027-01-01T17:20:35.000Z'
id: SCEN-execution-fill-other-figures
type: scenario
---
Given a fief's order with a booked fill,
when the broker reports its execution ID again with another price or fee,
then nothing is booked or changed in the books, the report is kept once, the fief is suspended,
and the order is settled and the fief approved again only after the owner answered for the report.
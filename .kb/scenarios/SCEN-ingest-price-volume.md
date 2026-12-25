---
title: Given a price delivered without a volume, when it is translated, then it has none rather than zero
status: active
origin:
  kind: agent
  ref: Author decisions D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-25T02:20:06.286Z'
id: SCEN-ingest-price-volume
type: scenario
---
Given prices delivered with a volume, with zero and without one, when they are translated, then each keeps what it came with. Given a negative or unreadable volume, when it is translated, then the delivery is refused. Given a source's day before a split, when the eodhd connector delivers it, then its price has no volume. Given an instrument asked for under another symbol than its listing's, when it is delivered, then the close comes under both symbols and the volume under the listing's alone. Given a volume that is no number, when the day is read, then its close stays. Given a day read before it was over, when the next sync runs, then the day is read again.

Amounts and instruments are synthetic.
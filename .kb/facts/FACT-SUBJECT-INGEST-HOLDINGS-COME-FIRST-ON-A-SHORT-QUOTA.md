---
title: Ingest Holdings Come First On A Short Quota
status: active
fact_kind: subject
subject_key: ingest.holdings_come_first_on_a_short_quota
origin:
  kind: agent
  ref: design-decisions:D-93#3
  recorded_at: '2026-12-31T19:28:20.000Z'
id: FACT-SUBJECT-INGEST-HOLDINGS-COME-FIRST-ON-A-SHORT-QUOTA
type: fact
---
What D-93 decides on this: Where a market-data connector's quota runs short, the instruments the owner holds and the model portfolio's targets come before those of fiefs and the watch list.
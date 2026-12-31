---
title: Ingest Sync Request Carries Fief Instruments
status: active
fact_kind: subject
subject_key: ingest.sync_request_carries_fief_instruments
origin:
  kind: agent
  ref: design-decisions:D-93#1
  recorded_at: '2026-12-31T19:28:20.000Z'
id: FACT-SUBJECT-INGEST-SYNC-REQUEST-CARRIES-FIEF-INSTRUMENTS
type: fact
---
What D-93 decides on this: Each sync request to a market-data connector must carry the instruments the owner holds, the model portfolio's targets and, where its grant names them, the instruments fiefs may trade.
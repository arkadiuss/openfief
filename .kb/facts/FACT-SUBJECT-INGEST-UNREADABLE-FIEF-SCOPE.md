---
title: 'Subject: a sync while the fiefs can''t be read'
status: active
fact_kind: subject
subject_key: ingest.unreadable_fief_scope
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:37:54.088Z'
id: FACT-SUBJECT-INGEST-UNREADABLE-FIEF-SCOPE
type: fact
---
What the core asks a market-data connector to price in a sync for which it couldn't read the instruments the owner's fiefs may trade, and what it logs of that. It is not which fiefs' instruments are asked for when they can be read (ingest.fief_instrument_requests).
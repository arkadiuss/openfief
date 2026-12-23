---
title: The sweep deletes only the tickets expired by its time, in PostgreSQL
status: active
sourceFile: internal/modelrouter/postgres/asktickets_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 6: tickets swept only on the next Admit), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T22:24:09.947Z'
id: TEST-models-ask-tickets-pg-sweep
type: test
---
Against PostgreSQL (task test:pg), a table of three tickets, each holding a handed-out tool call: one that expired a minute before the sweep, one expiring exactly at the sweep's time and one valid a second longer. Store.ForgetExpiredAskTickets at that time reports one deletion for each of the first two, which then read as ErrNoAskTicket, and none for the third, which still updates. It would pass falsely if the delete compared with the issue time, as IssueAskTicket does, which the row expiring exactly at the sweep catches.
---
title: The core sweeps expired tickets at once and on its schedule until it stops
status: active
sourceFile: cmd/core/asktickets_sweep_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 6: tickets swept only on the next Admit), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T22:24:11.575Z'
id: TEST-core-ask-ticket-sweep-schedule
type: test
---
Runs sweepAskTickets over an in-memory fake sweeper with an interval of a millisecond and a fixed clock: the first sweep runs at once at the core's time, a second follows on the schedule after the first failed, the loop returns once its context is cancelled and sweeps no more, and the one failure is logged once by its kind, without the error's text. It would pass falsely if the fake's send blocked after the test stopped listening, which it does not: it gives up with the context.
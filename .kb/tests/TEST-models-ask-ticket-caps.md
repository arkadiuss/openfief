---
title: D-208's caps of a question and the ticket's arithmetic as table tests
status: active
sourceFile: internal/modelrouter/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:46.055Z'
id: TEST-models-ask-ticket-caps
type: test
---
Table tests of modelrouter.AskTicket: Take refuses another session, no session and an expired ticket, and a refused call leaves the ticket as it was; the output limit is what is left when zero, negative or too much is asked, never unbounded; Settle replaces the reservation with what the answer used and keeps each tool call handed out by ID, unnamed when its call did not offer the tool; each cap refuses with its own AskCapError, which is ErrAskQuestionSpent; a call without tools passes after the tool caps. It would pass falsely if Take read the clock of the caller, which the expiry rows catch.
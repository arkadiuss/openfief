---
title: A ticket continues only its own conversation
status: active
sourceFile: internal/modelrouter/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 1: a ticket not bound to its question), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:13:03.371Z'
id: TEST-models-ask-ticket-conversation
type: test
---
A table of next calls after a first call of a system prompt and a question: the same messages, the next round and a relabelled tier continue and bind the new count; another question, a fresh conversation, the question dropped, the messages reordered, another role for the same text and text moved between two messages are refused with ErrAskOtherConversation, an ErrNoAskTicket, and the ticket is compared whole to be unchanged. The last case catches a digest without length prefixes.
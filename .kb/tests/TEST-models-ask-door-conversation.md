---
title: The Ask door refuses a call of another conversation
status: active
sourceFile: internal/modelrouter/app/askticket_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 1: a ticket not bound to its question), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:13:04.441Z'
id: TEST-models-ask-door-conversation
type: test
---
Through app.Ask over the router fixture: after a round that hands out a tool call, a call with another question, a changed system prompt or the question alone is refused as ErrAskOtherConversation and ErrNoAskTicket, reaches no provider, is audited as one refusal, and the question's own next round with the tool's result still goes.
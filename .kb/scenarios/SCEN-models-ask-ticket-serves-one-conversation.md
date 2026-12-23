---
title: A question's ticket serves the one conversation its first call starts
status: active
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 1: a ticket not bound to its question), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:12:58.639Z'
id: SCEN-models-ask-ticket-serves-one-conversation
type: scenario
---
Given a question's admission ticket whose first call sent some messages, when a later call presents the ticket, then it goes only if its messages start with those of the call before it, unchanged and in order (compared by role, text, the call a result answers and the tool calls held, never by the tier label), and may add more, as the tool loop does. Another question, a changed system prompt, dropped, reordered or re-roled messages, or text moved between messages are refused as ErrAskOtherConversation, an ErrNoAskTicket, audited, with no call, and the ticket stays bound as it was. The ticket keeps a chained SHA-256 of the messages and their count, never their text, in PostgreSQL across stores and replicas. The honest UI only appends, so it always continues its question.
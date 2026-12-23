---
title: A call the router never sent gives back what its ticket counted
status: active
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 2: a refused call still spends a slot), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T23:12:59.723Z'
id: SCEN-models-ask-unsent-call-given-back
type: scenario
---
Given a question's ticket, when the router refuses one of its calls before it sends anything to a provider (the switch or toggle off, no model the data may reach, the day's budget spent, a model it can't price, too many calls at once) or the caller gives up in the queue, then the ticket gets back the model call, the round with tools and the output tokens the call took, so a question refused that way still has all seven calls once the refusal is over. A call a provider was sent stays counted however it ends.
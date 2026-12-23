---
title: A question whose first call the budget couldn't count is refused at admission and not counted
status: active
origin:
  kind: agent
  ref: 'Ask-door follow-ups brief from the orchestrator (item 3: Admit doesn''t check pricing), after the alpha.2 reviews, 2026-12-22'
  recorded_at: '2026-12-22T22:55:55.357Z'
id: SCEN-models-ask-admit-refuses-what-the-budget-cant-count
type: scenario
---
Given a daily budget, when a question is admitted while a model its first call may go to (a call that offers tools with the question's T0, and T1 with opinions on) has no price the budget knows and doesn't run on the owner's hardware, as after a restart until the providers list their models, then the core refuses it with ErrNoPrice, FAILED_PRECONDITION, by the same rule the budget's guard refuses such a call, before it is counted: no ticket, no model call and no audit entry, and the person's allowance is untouched. A free model on the owner's hardware, an unpriced model the question may not reach and an installation without a budget admit it as before; a model that loses its price after admission is still refused at the call.
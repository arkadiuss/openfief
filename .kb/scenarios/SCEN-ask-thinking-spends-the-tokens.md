---
title: A model that only thinks ends a question for want of tokens
status: active
origin:
  kind: agent
  ref: The author's report on the Ask box with a model that thinks, from the first real deployment, 2026-12-29
  recorded_at: '2026-12-29T18:47:59.000Z'
id: SCEN-ask-thinking-spends-the-tokens
type: scenario
---
Given a model whose hidden thinking takes all of a question's output tokens, when a question is asked, then it ends as out of tokens, the card names the thinking and the limit, and the core logs the outcome with counts and nothing of the question.
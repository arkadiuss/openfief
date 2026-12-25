---
title: Given an error that wraps others, when the agent's answer is made, then it has one fixed code
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-248 in section 4 of docs/DESIGN.md, with the review of the pre-trade rules, 2026-12-24
  recorded_at: '2026-12-24T19:49:27.141Z'
id: SCEN-execution-agent-told-codes
type: scenario
---
Given each error a submission can end in, wrapped in a text of its own, when the agent's answer is made, then it has the code and none of the text. Given a rejected intent, when the answer is made, then it names the rules, without the version or the quote.

Amounts and instruments are synthetic.
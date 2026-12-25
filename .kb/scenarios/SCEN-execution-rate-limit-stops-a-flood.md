---
title: Given an agent over its rate limit, when it keeps sending, then one intent is rejected and the rest leave nothing
status: active
origin:
  kind: agent
  ref: Author decisions D-51, D-240, D-242, D-249, D-250 and D-273 in section 4 of docs/DESIGN.md, with the review of the rule set's branch, 2026-12-25
  recorded_at: '2026-12-25T03:35:29.604Z'
id: SCEN-execution-rate-limit-stops-a-flood
type: scenario
---
Given a limit of 3 intents a minute, when the agent sends 24, then 3 are judged, one is rejected for the limit and 20 leave no row and no event. Given an intent that another rule denies, when it is sent again and again, then it ends the same way. Given 16 intents that cross, when none is rejected yet, then 10 are let through to be. Given 300,000 rejected intents and 8 places that keep sending, when the owner kills the fief, then the first kill suspends it in less than a second.

Amounts and instruments are synthetic.
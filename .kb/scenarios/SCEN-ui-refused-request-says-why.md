---
title: The page of a request that came too late
status: active
origin:
  kind: agent
  ref: Author decisions D-211 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T20:37:52.000Z'
id: SCEN-ui-refused-request-says-why
type: scenario
---
Given a request that was refused because the fief changed since, when the owner opens its page, then it says that something the request names changed and that they can ask again. Given one that any other rule refused, then the page says what the rule means and that nothing was done.
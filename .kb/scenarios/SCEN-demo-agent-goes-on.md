---
title: The demo's agent goes on trading
status: active
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief that the demo's agent keeps trading after its played history, 2026-12-31
  recorded_at: '2026-12-31T23:03:31.000Z'
id: SCEN-demo-agent-goes-on
type: scenario
---
Given a demo whose history is played and whose owner does nothing more, when 90 days pass, or two years, then at most five trading days in a row had no order of the agent's and its fief is still active.
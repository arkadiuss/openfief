---
title: The Agents toggle stays off until agents run
status: active
origin:
  kind: agent
  ref: The security review's note on the Agents toggle, 2026-12-24
  recorded_at: '2026-12-25T15:37:27.389Z'
id: SCEN-models-unbuilt-feature
type: scenario
---
Given a core that runs no agent, when the owner turns the Agents toggle on, then it is refused and stays off, and the Models page offers no button for it.
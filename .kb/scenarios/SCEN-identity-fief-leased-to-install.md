---
title: Another agent gets the name of one with a fief
status: active
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T22:58:05.104Z'
id: SCEN-identity-fief-leased-to-install
type: scenario
---
Given a leased fief, when its agent's plugin is installed anew or restored, then the new one can't reach the fief, whatever the clocks say. Given the owner approves the fief again, then it can. Given no plugin of the agent is installed, when the owner approves, then the approval is refused and the fief stays as it was.
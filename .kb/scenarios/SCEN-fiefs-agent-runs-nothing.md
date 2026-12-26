---
title: No version of a fief's agent runs yet
status: active
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:42.574Z'
id: SCEN-fiefs-agent-runs-nothing
type: scenario
---
Given an agent whose plugin is installed and runs no version yet
When the owner is asked to approve a fief for it
Then the approval is refused for now, and the page says to settle the plugin's grant first
And a fief leased to it before keeps its agent.
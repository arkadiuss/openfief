---
title: What is no upgrade of a fief's agent
status: active
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's brief of that day
  recorded_at: '2026-12-26T15:37:03.112Z'
id: SCEN-fiefs-agent-upgrade-unseen
type: scenario
---
Given an active fief whose agent was upgraded to image 2
When a core still sees the plugin with image 1
Or the plugin changes but not its image
Or another install is there under the agent's name
Then nothing is entered.
Given a fief approved before images were kept
When its agent's image is seen for the first time
Then the page has it and no upgrade is entered.
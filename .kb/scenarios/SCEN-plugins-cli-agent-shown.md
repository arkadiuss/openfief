---
title: Given an agent plugin, when the owner installs it, then the screen says what it is told and may do
status: active
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: SCEN-plugins-cli-agent-shown
type: scenario
---
Given a plugin with the agent capability, when the owner installs it or upgrades to it, then the screen says before they confirm that it trades for a fief they lease to it. Given any other plugin, then it doesn't.
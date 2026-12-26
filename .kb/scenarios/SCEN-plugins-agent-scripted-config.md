---
title: Given the scripted agent, when the owner installs it, then its config names one of its scripts
status: active
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:21:57.000Z'
id: SCEN-plugins-agent-scripted-config
type: scenario
---
Given the scripted agent's manifest, then it asks for the agent capability and for nothing else. Given a config that names none of its scripts, when the agent starts, then it stops.
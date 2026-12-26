---
title: Given a script's intents, when an answer gets lost or the fief takes none, then nothing is sent twice or in vain
status: active
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:59:45.000Z'
id: SCEN-plugins-agent-scripted-sends
type: scenario
---
Given an intent whose answer got lost, when the scripted agent sends it again, then it has the same ID, and it gives up after three times. Given a kill, a fief that isn't active, draft-only mode or the rate limit, when an intent is refused for it, then the agent ends the wake as done and sends no other. Given a wake that only an event caused, then only the trade script sends anything.
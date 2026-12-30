---
title: The demo's year is played once
status: active
origin:
  kind: agent
  ref: Author decisions D-68, D-183 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T13:26:23.000Z'
id: SCEN-demo-history-played
type: scenario
---
Given a demo that was just loaded and its agent installed, when the history is played, then every step has its turn through the gateway, the run's passkey is removed with the note that the history is complete, and nothing waits for the owner. When it is run again, then it changes nothing. When an earlier run broke off, then it refuses and says to load the demo again.
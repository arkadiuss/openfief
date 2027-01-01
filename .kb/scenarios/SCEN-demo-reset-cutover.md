---
title: A script token issued after a reseed
status: active
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
id: SCEN-demo-reset-cutover
type: scenario
---
Given a core that ran while its demo was reset, and a script token issued without grants afterwards, when the core starts again, then the token is given no grant.
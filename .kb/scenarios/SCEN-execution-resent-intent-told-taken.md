---
title: An intent sent again after its fief takes none any more
status: active
origin:
  kind: agent
  ref: Author decisions D-242 and D-248 in section 4 of docs/DESIGN.md, with the finding of a review of the agents' contract, 2026-12-30
  recorded_at: '2026-12-30T10:43:20.000Z'
id: SCEN-execution-resent-intent-told-taken
type: scenario
---
Given an intent that was taken, when a kill, a lower mode, an uninstall, a new thesis version or its own expiry has the fief refuse new ones and the agent sends it again, then the agent is told that its ID is taken. When it sends a new one, then it is told why that one is refused.
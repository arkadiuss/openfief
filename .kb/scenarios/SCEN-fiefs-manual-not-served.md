---
title: Given a core that doesn't serve orders placed by hand, when a fief would get manual mode, then it is refused
status: active
origin:
  kind: agent
  ref: D-291 and D-269 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 to refuse manual mode where the core doesn't serve it
  recorded_at: '2026-12-30T13:17:36.978Z'
id: SCEN-fiefs-manual-not-served
type: scenario
---
Given a core that doesn't serve orders placed by hand and a proposed fief on an account without a trading connection, when the owner asks for its approval in manual mode, then it is refused with the reason that this version can't run manual mode yet and the fief stays proposed, and it is approved as draft-only. Given a suspended fief that was in manual mode, when the owner makes it active again without another mode, then it is refused by the same rule, and as draft-only it becomes active.
---
title: The thesis changes while the fief runs
status: active
origin:
  kind: agent
  ref: Coordinator session's brief on the thesis a fief follows, 2026-12-25
  recorded_at: '2026-12-25T16:09:55.873Z'
id: SCEN-views-fief-thesis-now
type: scenario
---
Given a fief approved with version 1 of its thesis, when the thesis is at version 2, then the fief's page shows the text of version 2 and says that the owner read version 1. Given an approved version whose text no longer has the hash the owner signed, then no text is shown.
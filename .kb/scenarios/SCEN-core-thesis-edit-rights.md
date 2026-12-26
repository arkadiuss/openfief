---
title: Given a leased fief, when the owner edits its thesis, then its agent may read the new version and no other
status: active
origin:
  kind: agent
  ref: Author decisions D-229, D-261, D-297 and D-301 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the thesis a fief follows, 2026-12-26
  recorded_at: '2026-12-26T07:52:48.000Z'
id: SCEN-core-thesis-edit-rights
type: scenario
---
Given a leased fief, when the owner edits its thesis, then its agent may read the new version and no other, and whoever holds the thesis grant may read each version that was the latest while the fief was leased. Given a fief that is over or only proposed, then the edit gives nobody anything through it.
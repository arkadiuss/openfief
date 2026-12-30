---
title: A connector is upgraded
status: active
origin:
  kind: agent
  ref: Author decisions D-109 and D-112 in docs/DESIGN.md, 2026-12-30
  recorded_at: '2026-12-30T11:21:52.000Z'
id: SCEN-ingest-declared-while-starting
type: scenario
---
Given a connector that declares statement files, when another image of it starts and none runs yet, then it still counts as declaring them; once the new version runs, that one's manifest counts.
---
title: A narrowed view plugin is refused at once
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-46
  recorded_at: '2027-01-02T05:46:52.000Z'
id: SCEN-core-narrowed-grant-token
type: scenario
---
Given a view plugin whose token the core remembers, when its grant is narrowed or taken back and the core's watch has the new status, then its next call is reviewed again and refused where the grant no longer allows it.
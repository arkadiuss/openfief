---
title: SpiceDB's restored database gets the core's schema again
status: active
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:21.772Z'
id: SCEN-identity-schema-restored
type: scenario
---
Given a running core, when SpiceDB's database is restored or replaced and holds an older schema or none, then the core's next reconcile writes its own again, without a restart.
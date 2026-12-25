---
title: SpiceDB's restored database gets the core's schema again
status: active
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:41.935Z'
id: SCEN-identity-schema-restored
type: scenario
---
Given a running core, when SpiceDB's database is restored or replaced and holds an older schema or none, or another core wrote its own, then the core's next reconcile writes its own again, without a restart.
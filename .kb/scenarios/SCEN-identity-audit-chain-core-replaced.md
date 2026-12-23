---
title: No entry is lost while an old core is replaced by one with the audit chain
status: active
origin:
  kind: agent
  ref: The coordinator session's brief for landing the audit chain, 2026-12-23
  recorded_at: '2026-12-23T18:30:31.399Z'
id: SCEN-identity-audit-chain-core-replaced
type: scenario
---
Given an install with audit entries waiting in the outbox, when a core with the audit chain upgrades it, then the new core writes each waiting entry once, with the time of its change. Given an older core still running after the upgrade, when it makes a change that writes its entry directly, then the change is refused whole; when it makes one through the outbox, then the change is made and its entry waits until the new core writes it. The log stays one chain.
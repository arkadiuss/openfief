---
title: Writers at once leave one audit chain
status: active
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:26.101Z'
id: SCEN-identity-audit-chain-one-writer
type: scenario
---
Given two cores and many writers of audit entries, when they write at once, directly, in changes and through the outbox, then every entry follows the one before it, no two follow the same one, and a change that rolls back leaves no entry and no gap in the chain.
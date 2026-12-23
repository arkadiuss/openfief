---
title: The audit chain's encoding is pinned and covers every field, and each kind of damage is found
status: active
sourceFile: internal/identity/auditchain_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-250, second sentence, docs/DESIGN.md, with the coordinator session's brief for the audit chain, 2026-12-23
  recorded_at: '2026-12-23T16:06:22.087Z'
id: TEST-identity-audit-chain-domain
type: test
---
Pure: the hashes of version 1 against ones computed outside the code; a hash that changes with every field; a chain of five entries with a field, a hash, or both changed, an entry removed, inserted or moved, or of an unknown version, each reported at the right entry with the last good one; a kept head that is still there, missing or different; what a report counts; and the text form of a head.
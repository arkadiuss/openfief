---
title: Identity takes the same IDs as the kernel
status: active
sourceFile: internal/identity/recordid_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T17:03:00.882Z'
id: TEST-identity-record-id
type: test
---
Identity has its own check of a subject's ID, so a fief proposed under an ID the kernel takes has to be one that can be approved. Both are asked about every character up to U+0250, first and later in an ID.
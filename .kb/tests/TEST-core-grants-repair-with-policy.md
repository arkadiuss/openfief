---
title: A clean-up that failed is tried again with the policy
status: active
sourceFile: cmd/core/viewplugingate_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T23:29:44.465Z'
id: TEST-core-grants-repair-with-policy
type: test
---
Under task test:pg: with --authz=policy, revoking what an uninstalled plugin held is tried again after a failure, as it is with SpiceDB.
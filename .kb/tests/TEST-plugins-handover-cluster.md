---
title: A handover removes what only the CLI wrote, on a real API server
status: active
sourceFile: internal/plugins/operator/handover_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:24:37.000Z'
id: TEST-plugins-handover-cluster
type: test
---
TestHandover on envtest: a permission deleted in Git before the handover goes with it, one deleted after goes with the next apply, nothing differing changes no generation and restarts nothing, a handover is refused until Git applied both and holds the required fields, and what kubectl wrote stays.
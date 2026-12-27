---
title: The status while a plugin's image changes
status: active
sourceFile: internal/plugins/operator/imagechange_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-256 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:59:23.000Z'
id: TEST-operator-image-change
type: test
---
Over envtest's API server, with writes that fail: the status before the Deployment changes, the allow-list afterwards, and the status once the new version has started. A changed config with the same image and a reconcile that changes nothing.
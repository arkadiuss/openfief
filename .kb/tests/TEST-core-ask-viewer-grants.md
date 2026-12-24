---
title: The Ask box's tools read with the asker's own session through the core's read API
status: active
sourceFile: cmd/core/askmodel_test.go
verification_scope: integration
origin:
  kind: agent
  ref: 'Task A1 brief from the orchestrator: the Ask box''s conversation moves into the core, as D-231 decides, 2026-12-23'
  recorded_at: '2026-12-23T10:11:26.509Z'
id: TEST-core-ask-viewer-grants
type: test
---
In cmd/core: a viewer granted one account asks, a scripted model calls the box's tools over the core's own read API and a real Postgres, and what the model was sent names that account and no other, while the owner's question reads both; without a model the service says so. It is called from the test of what a viewer sees, which seeds the grants, so it is skipped with that one where no database is given.
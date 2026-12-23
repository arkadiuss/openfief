---
title: Only the plugin that serves browsers is admitted to the Ask box's door
status: active
sourceFile: cmd/core/auth_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T07:42:50.115Z'
id: TEST-core-ask-only-the-built-in-ui
type: test
---
With a fake TokenReview and Plugin resources: newBrowserCallers admits the view plugin with a browser path and refuses a view plugin without one (which newCallers still admits), a connector with a browser path, the core's account and an unauthenticated token, and refuses everyone outside a cluster.
---
title: No view plugin reads before the start's sweeps
status: active
sourceFile: cmd/core/viewplugingate_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T23:29:44.332Z'
id: TEST-core-view-plugins-after-sweep
type: test
---
Under task test:pg, over the real stores: view plugins get an unavailable answer until both sweeps succeeded, the browser and script tokens are served meanwhile, a sweep that failed is tried until the plugins are read, and the core logs that it keeps plugins out.
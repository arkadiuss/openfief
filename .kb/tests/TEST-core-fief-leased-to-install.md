---
title: A fief is leased to the agent installed at its approval
status: active
sourceFile: cmd/core/fiefsync_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T22:58:04.996Z'
id: TEST-core-fief-leased-to-install
type: test
---
Under task test:pg, over the real stores and an in-memory SpiceDB: an approval, and one after a stop, keeps the UID of the plugin installed then; another under its name gets nothing of the fief until the next approval; an approval waits while the plugins can't be read, and one of a fief whose agent isn't installed is refused and changes nothing.
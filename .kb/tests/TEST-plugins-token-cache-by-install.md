---
title: A token checked for one install isn't taken for the next
status: active
sourceFile: internal/plugins/app/tokencache_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's findings on the agents' rights, 2026-12-25
  recorded_at: '2026-12-25T23:29:44.409Z'
id: TEST-plugins-token-cache-by-install
type: test
---
Over a fake reviewer, and in cmd/core over the fake cluster: what the cache remembers of a plugin's token holds only while the install with that UID is there.
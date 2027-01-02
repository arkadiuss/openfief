---
title: A wake and its review are served
status: active
sourceFile: cmd/core/fiefwakeread_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-297 and D-298 and D-320, with the coordinator session's brief on reading the agent's reviews, 2027-01-02
  recorded_at: '2027-01-02T02:30:27.000Z'
id: TEST-core-fief-wake-read
type: test
---
On a disposable PostgreSQL through the real core: the owner reads a wake with its review, its order and the records stored with it, a viewer without the thesis grant neither, and the agent's symbol is passed to nobody.
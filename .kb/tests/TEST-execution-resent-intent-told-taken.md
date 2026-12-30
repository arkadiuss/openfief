---
title: An intent sent again after a kill, a lower mode, an uninstall or its expiry is told that its ID is taken
status: active
sourceFile: cmd/core/scriptedagents_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-242 and D-248 in section 4 of docs/DESIGN.md, with the finding of a review of the agents' contract, 2026-12-30
  recorded_at: '2026-12-30T10:47:57.000Z'
id: TEST-execution-resent-intent-told-taken
type: test
---
On PostgreSQL an intent is taken, then the fief takes none any more, for each reason in turn. Sent again it is told that its ID is taken; a new intent is told the reason, and so is one whose ID another fief has. When the ID can't be looked up, it is told that the gateway is unavailable.
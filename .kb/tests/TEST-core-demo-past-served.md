---
title: A core serves the demo while its past is played
status: active
sourceFile: cmd/core/servedpast_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the end-to-end trial in which a serving core ended the wakes of the played history, 2026-12-31
  recorded_at: '2026-12-31T15:25:19.000Z'
id: TEST-core-demo-past-served
type: test
---
On PostgreSQL, with the build tag demohistory: a whole core, but for its ports and SpiceDB, with its River client, its trading, its Inbox and its audit writer, serves the demo by the real clock, and its periodic jobs come up all the time instead of every minute. Beside it the run plays the year up to today to its end. The core woke no agent, no wake failed, and no approval ended nor did the Inbox change by today's clock; the core's trading then starts by itself. A history that stops on a refused call names the contract's reason. Without the gate on the wakes, the approvals or the Inbox the test fails, each tried on its own.
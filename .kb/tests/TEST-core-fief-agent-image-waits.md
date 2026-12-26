---
title: An upgrade that waits for its grant is none
status: active
sourceFile: cmd/core/fiefupgrades_test.go
verification_scope: integration
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:27.932Z'
id: TEST-core-fief-agent-image-waits
type: test
---
A fief approved while an upgrade of its agent waits, the upgrade taken back, asked for again, a moment in which nothing runs, the grant that lets it run without a new generation of the resource, and the version before again; a core whose watch is behind, one held up between its read and its entry, and an API server that doesn't answer; an approval while no version runs.
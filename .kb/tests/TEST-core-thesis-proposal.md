---
title: The owner accepts a proposed thesis once, and nothing else changes
status: active
sourceFile: cmd/core/thesisproposals_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-301, with the coordinator session's brief on proposed theses, 2027-01-02
  recorded_at: '2027-01-02T12:38:20.000Z'
id: TEST-core-thesis-proposal
type: test
---
On PostgreSQL: the next version and one audit entry naming the fief and the wake; both fiefs on the thesis follow it and no row of the fiefs changes; a wake without a review or a proposal, another fief's wake and a session that isn't the owner's are refused; a proposal under an older version is stale; the same wake twice, and twice at once, gives one version.
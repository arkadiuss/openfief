---
title: The evidence of a signed sale verified again
status: active
sourceFile: internal/identity/webauthn/sale_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-30T13:32:41.604Z'
id: TEST-identity-sale-evidence
type: test
---
Verifies the evidence kept with a sale against the sale it was made for, and refuses it for another percentage, other units, another origin or another key.
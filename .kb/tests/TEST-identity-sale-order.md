---
title: What the owner's passkey signs for a sale
status: active
sourceFile: internal/identity/sale_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-30T13:32:37.289Z'
id: TEST-identity-sale-order
type: test
---
The challenge of a sale changes with each of its parts, the percentage, each holding's fief, instrument, units, pricing and price, the session, the origin, the expiry and the nonce, and a sale without holdings or with a text that is too long is refused.
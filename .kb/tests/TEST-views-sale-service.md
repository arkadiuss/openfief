---
title: The sale service
status: active
sourceFile: internal/views/connectapi/sales_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-287 and D-306 in section 4 of docs/DESIGN.md, with the author's answers on the sale page and what its signature covers as the coordinator session relayed them, and that session's brief of 2026-12-30
  recorded_at: '2026-12-31T10:55:16.156Z'
id: TEST-views-sale-service
type: test
---
Serves the preview, the signature, the sale and the cancel only to the owner's session; refuses a sale of nothing, more holdings than one takes, units, prices and pricings that are none; says what came of each fief; and gives each refusal its code and reason without a part of the signature or of the store's error in the answer or the log.
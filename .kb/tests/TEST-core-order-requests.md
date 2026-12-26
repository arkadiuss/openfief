---
title: The requests of orders end, leave room and are missed
status: active
sourceFile: cmd/core/orderrequests_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:20:21.329Z'
id: TEST-core-order-requests
type: test
---
On PostgreSQL: a request ends with its intent and when the fief becomes manual, a denial just before that leaves the order alone, one fief's orders leave room for another's, the owner is told of an order that wasn't asked about, a recorded kill keeps a lease, a mode and a rule change back, the fee set aside is signed, and the removal of a passkey owes nothing for an order that was sent.
---
title: A schema that took the place of the core's is replaced by it
status: active
sourceFile: internal/identity/spicedb/grants_contract_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:21.699Z'
id: TEST-identity-schema-restored
type: test
---
Under task test:authz, against a real SpiceDB: two reconciles write the schema once, though SpiceDB gives it back in a text of its own; after an older schema that takes the same relationships and denies the owner a change, the next reconcile writes the core's and the change is allowed again. Over in-memory fakes also when none is held.
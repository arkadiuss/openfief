---
title: A schema that took the place of the core's is replaced by it
status: active
sourceFile: internal/identity/spicedb/grants_contract_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:41.385Z'
id: TEST-identity-schema-restored
type: test
---
Under task test:authz, against a real SpiceDB: a reconcile that finds the core's schema writes none; after an older schema that takes the same relationships and denies the owner a change, the next one writes the core's and the change is allowed again; an empty SpiceDB gets it. Over in-memory fakes also when another core writes its own right after this one's write.
---
title: 'Approvals in PostgreSQL: one use for two consumers, in the consumer''s transaction, and a record that never changes'
status: active
sourceFile: internal/identity/postgres/approvals_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:33.524Z'
id: TEST-identity-approval-postgres
type: test
---
Under task test:pg, over the real store and migrations: an approval stored and read whole; a use that commits and rolls back with the consumer's own change; a second consumer that waits for the first and is refused, or makes its change when the first rolls back; late steps refused by the conditional write; the table refusing a changed request or evidence, a deletion and a second pending request; expiry; a passkey's counter used once; and an approval finished against a revoked session or a disabled passkey refused.
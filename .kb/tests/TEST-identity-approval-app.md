---
title: 'Approvals over an in-memory store: the owner alone approves, once, in time and for what was signed'
status: active
sourceFile: internal/identity/app/approvals_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:32.640Z'
id: TEST-identity-approval-app
type: test
---
Over the real WebAuthn adapter, a software authenticator and an in-memory store: the whole path with its audit entries; a use for another content, twice, of a tampered record, of a change that fails; the expiry at its edge; a later request superseding the pending one, open or approved; a withdrawal and a denial; no session, a read session, a viewer, a revoked session and another origin refused every call; a replayed ceremony, another request's assertion, another session's ceremony, a disabled or removed passkey and a counter that went back refused; a page that shows another content refused before the signature; no decision without its audit entry; and evidence that verifies after the passkey is gone.
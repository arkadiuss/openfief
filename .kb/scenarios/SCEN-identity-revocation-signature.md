---
title: Given a signature for one fief, when it is handed in for another, then nothing is revoked
status: active
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:24.149Z'
id: SCEN-identity-revocation-signature
type: scenario
---
Given a revocation begun for one fief, when the signature handed in is of another fief, of a kill, of another session, used before or expired, or its passkey was removed meanwhile, then no revocation comes back. Given a database that can't store the passkey's use, then none comes back either. Given a viewer or a demo visitor, then none can be begun.

Amounts and instruments are synthetic.
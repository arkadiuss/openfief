---
title: Given an active fief with an open order, when the owner signs its revoking, then it is revoked, its order is cancelled and its signature verifies again
status: active
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:17.952Z'
id: SCEN-fiefs-revocation-signed
type: scenario
---
Given an active fief with an order open at the simulated broker, when the owner signs its revoking with their passkey, then the fief is revoked and the order cancelled, the signature kept with it verifies for that fief and for no other, and what it held is the owner's once the order is settled. Given a revocation that lacks a part of its signature, or one of another fief, then the store keeps no revoke.

Amounts and instruments are synthetic.
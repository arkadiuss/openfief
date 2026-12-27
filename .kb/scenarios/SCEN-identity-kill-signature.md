---
title: Given a signed kill, when it is handed in again, for another scope or from another session, then it is refused
status: active
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:23.869Z'
id: SCEN-identity-kill-signature
type: scenario
---
Given a kill the owner signed, when it is handed in, then it comes back with the scope that was asked for and evidence that verifies again. Given one handed in twice, with another kill's signature, in another session, on another origin, after five minutes, after the passkey is removed or after signing out, then it is refused. Given a database that can't store the passkey's use, when a good signature is handed in, then the kill goes on and says so.

Amounts and instruments are synthetic.
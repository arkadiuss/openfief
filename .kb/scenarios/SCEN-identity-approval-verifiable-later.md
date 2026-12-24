---
title: An approval's signature verifies after its passkey is removed
status: active
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:41.255Z'
id: SCEN-identity-approval-verifiable-later
type: scenario
---
Given an approval and its evidence, when the passkey that signed it has been removed and no session or browser is at hand, then a function of the record alone verifies the signature; and when any byte of the request or the evidence differs, it doesn't.
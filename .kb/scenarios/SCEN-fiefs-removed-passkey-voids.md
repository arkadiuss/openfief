---
title: The passkey that approved a fief is removed
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to have the removal of a passkey void the approvals of fiefs, 2026-12-25
  recorded_at: '2026-12-25T01:27:24.027Z'
id: SCEN-fiefs-removed-passkey-voids
type: scenario
---
Given a fief that is approved and not yet active, when the owner removes the passkey that approved it, then the fief is proposed again, says that a removed passkey is why, and can be approved with another passkey.
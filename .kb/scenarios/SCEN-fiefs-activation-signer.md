---
title: A passkey is removed while its fief is activated
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the voided approvals, 2026-12-25
  recorded_at: '2026-12-25T10:28:17.623Z'
id: SCEN-fiefs-activation-signer
type: scenario
---
Given an approved fief and the removal of the passkey that approved it, when the fief is activated at that moment or before the approval is voided, then it is active before the passkey goes, or isn't activated at all.
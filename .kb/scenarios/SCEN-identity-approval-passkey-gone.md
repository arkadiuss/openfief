---
title: A removed passkey voids the approvals it signed and nothing applied
status: active
origin:
  kind: agent
  ref: design-decisions:D-276, docs/DESIGN.md at 9c839c5b, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T21:21:56.198Z'
id: SCEN-identity-approval-passkey-gone
type: scenario
---
Given approvals one passkey signed, one applied and one not, when the owner removes that passkey, then the one not applied is withdrawn in the same transaction and can't be used, and the applied one stands and its evidence still verifies. Given a use or an approval being finished at the same moment, then either the change is made and stands, or the approval is withdrawn and no change is made.
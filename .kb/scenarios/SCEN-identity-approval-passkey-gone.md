---
title: A removed passkey voids the approvals it signed and nothing applied
status: active
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:51:14.306Z'
id: SCEN-identity-approval-passkey-gone
type: scenario
---
Given approvals one passkey signed, one applied and one not, when the owner removes that passkey, then from that moment the one not applied can't be used, and it is withdrawn just after, or within a minute when something holds it; the applied one stands and its evidence still verifies. Given a use or an approval being finished at the same moment, then either the change is made and stands, or no change is made and the approval ends unused.
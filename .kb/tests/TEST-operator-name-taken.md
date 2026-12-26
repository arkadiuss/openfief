---
title: An object the operator didn't make keeps a plugin of its name from running
status: active
sourceFile: internal/plugins/operator/reinstall_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T17:15:34.000Z'
id: TEST-operator-name-taken
type: test
---
Over envtest's API server: a hand-made ServiceAccount with a pull secret and another's Deployment have the name of a plugin's own. Both stay, the status names the one in the way, and the plugin runs once both are gone.
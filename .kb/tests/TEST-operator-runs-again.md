---
title: A version that ran starts again after an outage while an upgrade waits
status: active
sourceFile: internal/plugins/operator/runsagain_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-16 and D-27 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T18:52:22.000Z'
id: TEST-operator-runs-again
type: test
---
Over envtest's API server, with an upgrade that waits for a host: the core's Service can't be found, the registry doesn't answer, and another's Deployment has the plugin's name, each tried twice. The status says that nothing runs and which version ran last, and that version runs again afterwards. A grant taken back meanwhile leaves none.
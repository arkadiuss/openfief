---
title: On kind and k3d a replaced plugin's tokens are refused
status: active
sourceFile: test/e2e/replacedplugin_test.go
verification_scope: end_to_end
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review finding N-1 on a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T15:32:34.000Z'
id: TEST-e2e-replaced-plugin
type: test
---
The built nbp-fx image installed twice under one name on a local cluster, the second time while the first one's pod is still shutting down, with a token bound to that pod and one of its ServiceAccount.
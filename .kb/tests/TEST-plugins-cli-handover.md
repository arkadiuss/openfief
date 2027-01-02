---
title: Handover asks first and refuses what is not in Git; an upgrade of a Git instance asks apart
status: active
sourceFile: internal/plugins/cli/handover_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:24:37.000Z'
id: TEST-plugins-cli-handover
type: test
---
TestRunHandover runs openfief plugin handover against a fake cluster: confirmed, declined, --yes, nothing differing, not applied by Git, a required field only the CLI holds, and nothing held. TestRunUpgradeInGit checks the separate question that --yes does not answer.
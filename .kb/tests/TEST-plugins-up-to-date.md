---
title: UpToDate is True only while the asked version runs
status: active
sourceFile: internal/plugins/operator/uptodate_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:55:45.000Z'
id: TEST-plugins-up-to-date
type: test
---
TestUpToDate on envtest: no grant, unsigned, rolling out, stalled, running, and refused upgrades that leave the old version ready: more permissions, a config the signed schema rejects, an unsigned image. TestInstancesCreateAndList and TestWriteInstances check what plugin list shows.
---
title: After an upgrade in place, core audit verify passes, and passes again against the head kept before a later change
status: active
origin:
  kind: agent
  ref: The coordinator session's request that the cluster upgrade test runs core audit verify (D-250), 2026-12-23
  recorded_at: '2026-12-23T22:10:09.110Z'
id: SCEN-e2e-upgrade-audit-chain-verifies
type: scenario
---
Given an install of a published release upgraded in place to the release candidate on a local cluster, when core audit verify is run in the core's pod, then it exits 0 and reports at least the entries the published release had written, and the upgrade's own; and when one more script token is issued and its entry has entered the log, then core audit verify with --expect-head set to the head printed before exits 0 and reports more entries and another head.

Assumptions: 2026.11.0-alpha.1 has no audit log, so from it the count before is none; a later published release brings entries the upgrade chains.
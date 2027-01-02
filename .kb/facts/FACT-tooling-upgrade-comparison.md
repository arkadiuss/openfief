---
title: Upgrade comparison
status: active
fact_kind: subject
subject_key: upgrade comparison
origin:
  kind: agent
  ref: test/e2e/snapshot_test.go, CI run 53210320954
  recorded_at: '2027-01-01T23:23:06.000Z'
id: FACT-tooling-upgrade-comparison
type: fact
---
The end-to-end upgrade run's check that what a published release stored is unchanged after the upgrade, by the hashes of its rows (test/e2e/snapshot_test.go, test/e2e/snapshotcheck). It is not the migrations' own PostgreSQL tests, and not the ledger's double-entry check.
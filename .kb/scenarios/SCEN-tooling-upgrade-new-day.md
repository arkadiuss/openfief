---
title: An upgrade run crosses midnight in the core time zone
status: active
origin:
  kind: agent
  ref: test/e2e/snapshot_test.go, CI run 53210320954
  recorded_at: '2027-01-01T23:23:06.000Z'
id: SCEN-tooling-upgrade-new-day
type: scenario
---
Given a snapshot taken before midnight in the core's time zone, when the upgraded core values the new day, then the comparison passes, and it still fails for a row of an earlier day added or changed.
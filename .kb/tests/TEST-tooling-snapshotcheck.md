---
title: The upgrade comparison lets only later days be added
status: active
sourceFile: test/e2e/snapshotcheck/compare_test.go
verification_scope: unit
origin:
  kind: agent
  ref: test/e2e/snapshot_test.go, CI run 53210320954
  recorded_at: '2027-01-01T23:23:06.000Z'
id: TEST-tooling-snapshotcheck
type: test
---
Table cases over hashed rows, with no cluster: rows of a day after the newest one of the first snapshot may be added to a table with rows per day, and a day reached may move past it; a row of an older day or of the newest day added, changed or gone fails, as do an earlier day reached, another account, and a row added to a table without days.
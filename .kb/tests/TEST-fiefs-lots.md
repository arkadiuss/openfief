---
title: Table test of consuming a fief's lots
status: active
sourceFile: internal/fiefs/app/lots_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-249, and the review of alpha.4 on the order of a fief's lots
  recorded_at: '2027-01-01T16:50:43.000Z'
id: TEST-fiefs-lots
type: test
---
Consumes part of, exactly and more than the lots of one instrument, oldest first, and checks the cost taken and the lots left. Lots of one day are consumed in the order of their fills, lots of one instant by their keys, and a lot with no time first.
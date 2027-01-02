---
title: A remembered plugin token ends with the grant it was accepted on
status: active
sourceFile: cmd/core/viewplugingate_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-46
  recorded_at: '2027-01-02T05:46:52.000Z'
id: TEST-core-narrowed-grant-token
type: test
---
Over fake clients and the plugin watch: a view plugin's token is accepted at both doors and remembered; the grant is taken back, view narrowed away or the browser path dropped, and the next call is refused where it should be; an unchanged grant costs no new review.
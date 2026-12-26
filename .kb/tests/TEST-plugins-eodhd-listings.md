---
title: eodhd keeps the listing it found
status: active
sourceFile: plugins/eodhd/listings_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:09:54.626Z'
id: TEST-plugins-eodhd-listings
type: test
---
Syncs with a kept listing that is recent, old, of another exchange or unknown to EODHD, and checks which requests are sent. Instruments are synthetic.
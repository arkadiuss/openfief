---
title: The eodhd plugin keeps what it fetched when EODHD refuses further requests
status: active
sourceFile: plugins/eodhd/quota_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Coordinator session's brief on EODHD's used-up quota, 2026-12-25
  recorded_at: '2026-12-25T04:25:55.297Z'
id: TEST-plugins-eodhd-quota
type: test
---
Syncs day after day against a fake EODHD that answers a set number of requests and then refuses.